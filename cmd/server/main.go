package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"islandsim/internal/anomalies"
	"islandsim/internal/sim"
	"islandsim/internal/storage"
	"islandsim/web"
)

type clientCommand struct {
	Type      string `json:"type"`
	Pass      string `json:"pass"`
	Speed     int    `json:"speed"`
	Seed      int64  `json:"seed"`
	AnomalyID string `json:"anomalyId"`
}

type authRequest struct {
	Pass string `json:"pass"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func isValidAdminPass(input, expected string) bool {
	return len(input) > 0 && subtle.ConstantTimeCompare([]byte(input), []byte(expected)) == 1
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func main() {
	seed := time.Now().UnixNano() % 1_000_000_000
	adminPass := os.Getenv("ADMIN_PASS")
	if adminPass == "" {
		adminPass = "godmode"
		log.Println(`ADMIN_PASS not set; using default God Mode passphrase "godmode"`)
	}

	saveInterval := time.Duration(envInt("SAVE_INTERVAL_SEC", 60)) * time.Second
	idleSleepSec := envInt("IDLE_SLEEP_SEC", 0)
	maxCatchUpYears := envInt("MAX_CATCHUP_YEARS", 50)

	store, err := storage.OpenFromEnv()
	if err != nil {
		log.Fatalf("open snapshot store: %v", err)
	}
	defer store.Close()

	engine := sim.NewEngine(seed)
	engine.SetPopulationLimit(envInt("POPULATION_LIMIT", sim.PopulationLimit))
	anomalies.RegisterDefaults(engine)
	engine.SetMaxCatchUpDays(maxCatchUpYears * sim.DaysPerYear)
	if idleSleepSec > 0 {
		engine.SetIdleSleep(time.Duration(idleSleepSec) * time.Second)
	}

	var saveMu sync.Mutex
	persistNow := func(reason string) error {
		saveMu.Lock()
		defer saveMu.Unlock()
		payload, err := engine.ExportSnapshot()
		if err != nil {
			return err
		}
		if err := store.Save(payload, time.Now().UTC()); err != nil {
			return err
		}
		engine.MarkClean()
		log.Printf("Saved snapshot (%d KB, reason=%s) -> %s", len(payload)/1024, reason, store.Name())
		return nil
	}

	// Restore previous world and catch up any missed wall-clock time.
	if payload, savedAt, ok, err := store.Load(); err != nil {
		log.Printf("Warning: failed loading snapshot (%v); starting fresh world", err)
	} else if ok {
		if err := engine.ImportSnapshot(payload); err != nil {
			log.Printf("Warning: corrupt snapshot (%v); starting fresh world", err)
		} else {
			elapsed := time.Since(savedAt)
			days, took := engine.CatchUp(elapsed)
			log.Printf("Restored world from %s (offline %s -> caught up %d days in %s)",
				store.Name(), elapsed.Round(time.Second), days, took.Round(time.Millisecond))
			if days > 0 {
				if err := persistNow("post-catchup"); err != nil {
					log.Printf("Warning: post-catchup save failed: %v", err)
				}
			}
		}
	} else {
		log.Printf("No existing snapshot in %s; generated new world (seed=%d)", store.Name(), seed)
		if err := persistNow("initial"); err != nil {
			log.Printf("Warning: initial save failed: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go engine.Run(ctx)

	// Periodic background autosaver (only writes when simulation state changed).
	go func() {
		ticker := time.NewTicker(saveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if engine.IsDirty() {
					if err := persistNow("autosave"); err != nil {
						log.Printf("Autosave failed: %v", err)
					}
				}
			}
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(web.Assets)))

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWS(engine, adminPass, persistNow, w, r)
	})

	mux.HandleFunc("/api/citizen", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		detail, ok := engine.CitizenDetail(id)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(detail)
	})

	mux.HandleFunc("GET /api/building", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || id < 1 {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}
		detail, ok := engine.BuildingDetail(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(detail)
	})

	mux.HandleFunc("/api/analytics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(engine.Analytics())
	})

	mux.HandleFunc("GET /api/wildlife-history", func(w http.ResponseWriter, r *http.Request) {
		island := -1
		if raw := r.URL.Query().Get("island"); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil || value < 0 {
				http.Error(w, "invalid island", http.StatusBadRequest)
				return
			}
			island = value
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(engine.WildlifeReport(r.URL.Query().Get("species"), island))
	})

	mux.HandleFunc("/api/admin/verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req authRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		if !isValidAdminPass(req.Pass, adminPass) {
			http.Error(w, "invalid passphrase", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		log.Printf("Island Civilization Sim running at http://localhost%s (store=%s, idleSleep=%ds)",
			addr, store.Name(), idleSleepSec)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down and saving final snapshot...")
	if err := persistNow("shutdown"); err != nil {
		log.Printf("Final snapshot failed: %v", err)
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func handleWS(
	engine *sim.Engine,
	adminPass string,
	persistNow func(string) error,
	w http.ResponseWriter,
	r *http.Request,
) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// Wake-on-Visit: if the simulation was idle-sleeping, catch up missed days immediately.
	if days, took := engine.Wake(); days > 0 {
		log.Printf("Wake-on-visit caught up %d days in %s", days, took.Round(time.Millisecond))
	}

	initPayload, err := engine.InitJSON()
	if err != nil {
		return
	}
	if err := conn.WriteMessage(websocket.TextMessage, initPayload); err != nil {
		return
	}

	sub := engine.Subscribe()
	defer engine.Unsubscribe(sub)

	directCh := make(chan []byte, 8)
	done := make(chan struct{})
	defer close(done)

	sendDirect := func(msgType, text string) {
		if b, err := json.Marshal(map[string]string{"type": msgType, "message": text}); err == nil {
			select {
			case directCh <- b:
			default:
			}
		}
	}

	go func() {
		for {
			var msg []byte
			var ok bool
			select {
			case msg, ok = <-sub:
				if !ok {
					return
				}
			case msg = <-directCh:
			case <-done:
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var cmd clientCommand
		if err := json.Unmarshal(data, &cmd); err != nil {
			continue
		}

		if !isValidAdminPass(cmd.Pass, adminPass) {
			sendDirect("error", "God Mode passphrase required.")
			continue
		}

		switch cmd.Type {
		case "set_speed":
			engine.SetSpeed(cmd.Speed)
		case "new_seed":
			engine.ResetWorld(cmd.Seed)
			go func() {
				if err := persistNow("new-seed"); err != nil {
					log.Printf("Save after new_seed failed: %v", err)
				}
			}()
		case "trigger_anomaly":
			if err := engine.TriggerAnomaly(cmd.AnomalyID); err != nil {
				sendDirect("error", err.Error())
			}
		case "stop_anomaly":
			if err := engine.StopAnomaly(cmd.AnomalyID); err != nil {
				sendDirect("error", err.Error())
			}
		case "save_snapshot":
			if err := persistNow("manual"); err != nil {
				sendDirect("error", "Save failed: "+err.Error())
			} else {
				sendDirect("info", "Snapshot saved.")
			}
		}
	}
}
