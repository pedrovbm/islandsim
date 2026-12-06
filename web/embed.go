package web

import "embed"

//go:embed index.html style.css app.js analytics.js godmode.js
var Assets embed.FS
