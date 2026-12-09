package storage

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type TursoStore struct {
	endpoint string
	token    string
	client   *http.Client
}

type hranaArg struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type hranaStmt struct {
	SQL  string     `json:"sql"`
	Args []hranaArg `json:"args,omitempty"`
}

type hranaReqItem struct {
	Type string     `json:"type"`
	Stmt *hranaStmt `json:"stmt,omitempty"`
}

type hranaPipelineReq struct {
	Requests []hranaReqItem `json:"requests"`
}

type hranaPipelineResp struct {
	Results []struct {
		Type  string `json:"type"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Response *struct {
			Result struct {
				Rows [][]struct {
					Type  string `json:"type"`
					Value any    `json:"value"`
				} `json:"rows"`
			} `json:"result"`
		} `json:"response"`
	} `json:"results"`
}

func NewTursoStore(rawURL, token string) (*TursoStore, error) {
	httpURL := strings.TrimRight(rawURL, "/")
	if strings.HasPrefix(httpURL, "libsql://") {
		httpURL = "https://" + strings.TrimPrefix(httpURL, "libsql://")
	}
	if !strings.HasPrefix(httpURL, "https://") && !strings.HasPrefix(httpURL, "http://") {
		httpURL = "https://" + httpURL
	}

	s := &TursoStore{
		endpoint: httpURL + "/v2/pipeline",
		token:    token,
		client:   &http.Client{Timeout: 12 * time.Second},
	}

	const schema = `
	CREATE TABLE IF NOT EXISTS snapshots (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		saved_at INTEGER NOT NULL,
		payload TEXT NOT NULL
	);`
	if _, err := s.exec(schema, nil); err != nil {
		return nil, fmt.Errorf("init turso schema: %w", err)
	}
	return s, nil
}

func (s *TursoStore) Name() string {
	return "turso:" + strings.TrimSuffix(s.endpoint, "/v2/pipeline")
}

func (s *TursoStore) exec(sqlStmt string, args []hranaArg) (*hranaPipelineResp, error) {
	body, err := json.Marshal(hranaPipelineReq{
		Requests: []hranaReqItem{
			{Type: "execute", Stmt: &hranaStmt{SQL: sqlStmt, Args: args}},
			{Type: "close"},
		},
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("turso http %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed hranaPipelineResp
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Results) == 0 {
		return nil, fmt.Errorf("empty turso response")
	}
	if parsed.Results[0].Type == "error" && parsed.Results[0].Error != nil {
		return nil, fmt.Errorf("turso sql error: %s", parsed.Results[0].Error.Message)
	}
	return &parsed, nil
}

func (s *TursoStore) Load() ([]byte, time.Time, bool, error) {
	res, err := s.exec(`SELECT saved_at, payload FROM snapshots WHERE id = 1`, nil)
	if err != nil {
		return nil, time.Time{}, false, err
	}
	if res.Results[0].Response == nil || len(res.Results[0].Response.Result.Rows) == 0 {
		return nil, time.Time{}, false, nil
	}

	row := res.Results[0].Response.Result.Rows[0]
	if len(row) < 2 {
		return nil, time.Time{}, false, fmt.Errorf("malformed snapshot row")
	}

	savedUnix, err := strconv.ParseInt(fmt.Sprint(row[0].Value), 10, 64)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("parse saved_at: %w", err)
	}

	encoded := fmt.Sprint(row[1].Value)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("decode snapshot: %w", err)
	}
	return raw, time.Unix(savedUnix, 0).UTC(), true, nil
}

func (s *TursoStore) Save(payload []byte, savedAt time.Time) error {
	encoded := base64.StdEncoding.EncodeToString(payload)
	const query = `
	INSERT INTO snapshots (id, saved_at, payload)
	VALUES (1, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		saved_at = excluded.saved_at,
		payload = excluded.payload;`
	_, err := s.exec(query, []hranaArg{
		{Type: "integer", Value: strconv.FormatInt(savedAt.UTC().Unix(), 10)},
		{Type: "text", Value: encoded},
	})
	return err
}

func (s *TursoStore) Close() error { return nil }
