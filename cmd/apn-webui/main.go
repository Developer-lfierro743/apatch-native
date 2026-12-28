package main

import (
"encoding/json"
"log"
"net/http"
"os"
"strings"
"time"
)

const indexHTML = `<!doctype html><html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>apatch-native</title><style>body{margin:0;background:#0b1120;color:#e5e7eb;font-family:system-ui,sans-serif;padding:16px}.wrap{max-width:960px;margin:0 auto}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:12px;margin:12px 0}.card{background:#111827;border:1px solid #1f2937;border-radius:12px;padding:14px}button{border:1px solid #0284c7;background:#0369a1;color:#fff;padding:9px 14px;border-radius:8px;font-weight:600;cursor:pointer;margin-right:8px}pre{background:#020617;border:1px solid #1f2937;border-radius:10px;padding:12px;overflow:auto;max-height:280px}</style></head><body><div class="wrap"><h2>apatch-native · 127.0.0.1:8787</h2><button onclick="refresh()">Actualizar</button><button onclick="repairDNS()">Reparar DNS</button><button onclick="queue('gradle-stop')">Parar Gradle</button><div class="grid"><div class="card"><div>DNS</div><strong id="dns">—</strong></div><div class="card"><div>Symlink</div><strong id="lnk">—</strong></div><div class="card"><div>Hora</div><strong id="ts">—</strong></div></div><div class="card"><pre id="out">Cargando...</pre></div></div><script>async function refresh(){const d=await (await fetch('/api/status')).json();const b=d.resolv_body||'';document.getElementById('dns').textContent=b.includes('127.0.0.53')?'Stub 127.0.0.53':(b.includes('1.1.1.1')?'1.1.1.1 OK':'Revisar');document.getElementById('lnk').textContent=d.resolv_link||'(regular)';document.getElementById('ts').textContent=d.timestamp;document.getElementById('out').textContent=JSON.stringify(d,null,2)}async function repairDNS(){await fetch('/api/repair-dns',{method:'POST'});refresh()}async function queue(action){await fetch('/api/queue-action',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action})});refresh()}refresh();setInterval(refresh,5000)</script></body></html>`

func readSnippet(path string, maxBytes int) string {
b, err := os.ReadFile(path)
if err != nil {
return "err: " + err.Error()
}
s := string(b)
if len(s) > maxBytes {
s = s[:maxBytes] + "\n... (truncado)"
}
return s
}

func main() {
addr := "127.0.0.1:8787"
if v := os.Getenv("APN_WEBUI_ADDR"); v != "" {
addr = v
}
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/html; charset=utf-8")
_, _ = w.Write([]byte(indexHTML))
})
http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
link, _ := os.Readlink("/etc/resolv.conf")
body, _ := os.ReadFile("/etc/resolv.conf")
var mounts []string
for _, l := range strings.Split(readSnippet("/proc/mounts", 4096), "\n") {
if strings.Contains(l, "f2fs") || strings.Contains(l, "overlay") || strings.Contains(l, "dm-") {
mounts = append(mounts, l)
}
}
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]any{
"timestamp":   time.Now().UTC().Format(time.RFC3339),
"resolv_link": link,
"resolv_body": string(body),
"proc_route":  readSnippet("/proc/net/route", 2048),
"mounts":      mounts,
})
})
http.HandleFunc("/api/repair-dns", func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
return
}
_ = os.Remove("/etc/resolv.conf")
err := os.WriteFile("/etc/resolv.conf", []byte("nameserver 1.1.1.1\nnameserver 8.8.8.8\n"), 0644)
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]any{"ok": err == nil})
})
http.HandleFunc("/api/queue-action", func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
return
}
queuePath := os.Getenv("APN_QUEUE_FILE")
if queuePath == "" {
queuePath = "/data/data/com.termux/files/usr/tmp/apn-actions.queue"
}
var req struct{ Action string `json:"action"` }
_ = json.NewDecoder(r.Body).Decode(&req)
if req.Action != "gradle-stop" && req.Action != "net-check" {
http.Error(w, "unsupported action", http.StatusBadRequest)
return
}
f, err := os.OpenFile(queuePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
if err != nil {
w.WriteHeader(http.StatusInternalServerError)
return
}
defer f.Close()
_, _ = f.WriteString(time.Now().UTC().Format(time.RFC3339) + " " + req.Action + "\n")
w.Header().Set("Content-Type", "application/json")
_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "queued": req.Action})
})
log.Fatal(http.ListenAndServe(addr, nil))
}
