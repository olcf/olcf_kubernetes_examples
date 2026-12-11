package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const apiURL = "https://internal.s3m.olcf.ornl.gov/slurm/moderate/v0.0.44/lux/jobs"

var client = &http.Client{Timeout: 30 * time.Second}

// jobsHandler proxies the S3M jobs endpoint, adding the Authorization header
// so the token never reaches the browser.
func jobsHandler(token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, apiURL, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", token)
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "upstream request failed: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}

func main() {
	token := os.Getenv("S3M_TOKEN")
	if token == "" {
		log.Fatal("S3M_TOKEN environment variable is not set")
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "0.0.0.0:8080"
	}
	http.HandleFunc("/api/jobs", jobsHandler(token))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
	})
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

const page = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Lux Jobs</title>
<style>
body{font-family:system-ui,sans-serif;margin:1.5rem;color:#222}
h1{margin:0 0 .25rem}
#status{color:#666;font-size:.9rem;margin-bottom:1rem}
#status.err{color:#b00020}
table{border-collapse:collapse;width:100%;font-size:.9rem}
th,td{border:1px solid #ddd;padding:.35rem .6rem;text-align:left}
th{background:#f3f3f3;position:sticky;top:0}
tr:nth-child(even){background:#fafafa}
.RUNNING{color:#0a7d2c;font-weight:600}.PENDING{color:#b36b00;font-weight:600}
</style></head><body>
<h1>Lux Jobs</h1>
<div id="status">Loading…</div>
<div id="auth-banner" style="display:none;background:#fdecea;color:#b00020;
  border:1px solid #b00020;padding:.6rem 1rem;margin-bottom:1rem;font-weight:600">
  Your S3M token has expired or is invalid. Generate a new token, update S3M_TOKEN,
  and restart the server.
</div>
<table><thead><tr>
<th>Job ID</th><th>Name</th><th>User</th><th>Account</th><th>Partition</th><th>State</th>
<th>Nodes</th><th>CPUs</th><th>Submitted</th><th>Started</th><th>Time limit (min)</th>
</tr></thead><tbody id="rows"></tbody></table>
<script>
const cols = [
  j => j.job_id, j => j.name, j => j.user, j => j.account, j => j.partition,
  j => (j.state && j.state.current || []).join(","),
  j => j.nodes, j => j.required && j.required.CPUs,
  j => ts(j.time && j.time.submission), j => ts(j.time && j.time.start),
  j => { const l = j.time && j.time.limit; return l && l.set ? (l.infinite ? "∞" : l.number) : ""; }
];
function ts(s){ const n = Number(s); return n ? new Date(n*1000).toLocaleString() : "—"; }
async function refresh(){
  const st = document.getElementById("status");
  const banner = document.getElementById("auth-banner");
  try {
    const r = await fetch("/api/jobs", {cache:"no-store"});
	const text = await r.text();
	let data = null;
	try { data = JSON.parse(text); } catch(_) {}
	const isUnauthorized = r.status === 401 || r.status === 403 || (data && (data.code === 16 || data.message == "unauthorized"));
	if (isUnauthorized) {
		banner.style.display = "block";
		st.className = "err"
		st.textContent = "Not updating, authentication failed (" + new Date().toLocaleTimeString() + ")";
		return;
	}
	banner.style.display = "none";
    if(!r.ok) throw new Error("HTTP " + r.status + " " + (await r.text()).slice(0,200));
    const jobs = (data && data.jobs) || [];
    const tbody = document.getElementById("rows");
    tbody.replaceChildren();
    for(const j of jobs){
      const tr = document.createElement("tr");
      cols.forEach((f,i) => {
        const td = document.createElement("td");
        const v = f(j);
        td.textContent = v == null ? "" : v;
        if(i === 5) td.className = td.textContent.split(",")[0];
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    }
    st.className = "";
    st.textContent = jobs.length + " job(s) — updated " + new Date().toLocaleTimeString();
  } catch(e){
    st.className = "err";
    st.textContent = "Update failed: " + e.message + " (retrying in 10s)";
  }
}
refresh();
setInterval(refresh, 10000);
</script></body></html>`
