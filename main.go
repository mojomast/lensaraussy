package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/mojomast/lensaraussy/pkg/lensara"
)

const page = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Lensara</title><style>
:root{font-family:Inter,system-ui,sans-serif;color:#10202f;background:#eef7fa}body{margin:0}.wrap{max-width:1100px;margin:auto;padding:24px}header{background:linear-gradient(135deg,#0d7187,#54bfc7);color:white;padding:32px;border-radius:24px;box-shadow:0 20px 50px #0d718733}.grid{display:grid;grid-template-columns:1.1fr .9fr;gap:18px;margin-top:18px}@media(max-width:850px){.grid{grid-template-columns:1fr}}section,.card{background:white;border:1px solid #d6edf1;border-radius:20px;padding:18px;box-shadow:0 10px 30px #09546612}label{display:block;font-weight:700;margin-top:11px}input,select{width:100%;box-sizing:border-box;padding:10px;border:1px solid #b7d6dc;border-radius:12px}fieldset{border:1px solid #d6edf1;border-radius:16px;margin:12px 0}legend{font-weight:800;color:#0d7187}button{background:#0d7187;color:white;border:0;border-radius:14px;padding:12px 16px;font-weight:800;cursor:pointer;margin-top:14px}.score{height:10px;background:#e9f4f6;border-radius:99px;overflow:hidden}.score span{display:block;height:100%;background:#0d7187}.danger{background:#fff2f2;border-color:#ffcccc}.boundary{color:#a31818;font-weight:900}.pill{display:inline-block;background:#e6f7f7;color:#07515f;padding:4px 9px;border-radius:999px;margin:2px;font-size:12px}pre{white-space:pre-wrap;background:#08202a;color:#defbff;border-radius:16px;padding:14px;overflow:auto}</style></head><body><div class="wrap"><header><h1>Lensara</h1><p>Contact-lens hygiene, tear-film comfort, replacement drift, water exposure, and stop-and-call boundary cards. Local, deterministic, and non-diagnostic.</p></header><div class="grid"><section><h2>Daily lens card</h2><form id="f"><fieldset><legend>Lens profile</legend><label>Lens category<input name="lens_category" value="soft monthly"></label><label>Replacement schedule days<input name="replacement_schedule_days" type="number" value="30"></label><label>Day in cycle<input name="days_into_cycle" type="number" value="32"></label><label>Case age days<input name="case_age_days" type="number" value="128"></label><label>Solution opened days<input name="solution_opened_days" type="number" value="45"></label><label><input name="backup_glasses" type="checkbox"> Backup glasses available</label><label><input name="overnight_permission" type="checkbox"> Clinician overnight permission</label></fieldset><fieldset><legend>Wear load</legend><label>Wear hours<input name="wear_hours" type="number" step="0.5" value="13.5"></label><label>Screen load<select name="screen_load"><option>low</option><option>medium</option><option selected>high</option></select></label><label><input name="dry_air" type="checkbox" checked> Dry air/fans</label><label><input name="nap_or_sleep" type="checkbox"> Nap or sleep</label><label><input name="travel_day" type="checkbox" checked> Travel day</label></fieldset><fieldset><legend>Care process</legend><label><input name="handwash" type="checkbox" checked> Handwashing</label><label><input name="rub_rinse" type="checkbox"> Rub and rinse</label><label><input name="fresh_solution" type="checkbox"> Fresh solution</label><label><input name="topped_off" type="checkbox" checked> Topped off old solution</label><label><input name="case_air_dry" type="checkbox"> Case air-dried</label><label><input name="water_exposure" type="checkbox"> Water exposure</label></fieldset><fieldset><legend>Comfort & safety</legend><label>Dryness after hours<input name="dryness_after_hours" type="number" value="7"></label><label><input name="blur" type="checkbox" checked> Blur</label><label><input name="visible_film" type="checkbox" checked> Visible film</label><label><input name="repeated_drops" type="checkbox" checked> Repeated drops</label><label><input name="comfort_improves_fresh" type="checkbox" checked> Comfort improves with fresh lens</label><label><input name="pain" type="checkbox"> Pain</label><label><input name="marked_redness" type="checkbox"> Marked redness</label><label><input name="photophobia" type="checkbox"> Light sensitivity</label><label><input name="discharge" type="checkbox"> Discharge</label><label><input name="sudden_blur" type="checkbox"> Sudden blur</label></fieldset><fieldset><legend>Water and event boundaries</legend><label><input name="shower" type="checkbox"> Shower in lenses</label><label><input name="swim" type="checkbox"> Swim in lenses</label><label><input name="hot_tub" type="checkbox"> Hot tub</label><label><input name="tap_water_rinse" type="checkbox"> Tap-water rinse</label><label><input name="saliva" type="checkbox"> Saliva contact</label><label><input name="slept_in_lens" type="checkbox"> Slept in lens</label></fieldset><button>Analyze lens state</button></form></section><aside><div id="result" class="card"><h2>Lens state</h2><p>Submit the card to see evidence, scores, and a care packet.</p></div><div class="card"><h3>Safety posture</h3><p>Lensara never diagnoses, never extends wear schedules, never recommends swimming/sleeping in lenses, and never downgrades pain, marked redness, photophobia, discharge, sudden blur, injury, chemical exposure, or persistent foreign-body sensation.</p></div></aside></div></div><script>
function b(fd,n){return fd.get(n)==='on'} function n(fd,k){return Number(fd.get(k)||0)}
document.getElementById('f').addEventListener('submit', async e=>{e.preventDefault(); const fd=new FormData(e.target); const req={profile:{lens_category:fd.get('lens_category'),replacement_schedule_days:n(fd,'replacement_schedule_days'),days_into_cycle:n(fd,'days_into_cycle'),case_age_days:n(fd,'case_age_days'),solution_opened_days:n(fd,'solution_opened_days'),solution_system:'multipurpose',backup_glasses:b(fd,'backup_glasses'),overnight_permission:b(fd,'overnight_permission')},wear:{wear_hours:n(fd,'wear_hours'),screen_load:fd.get('screen_load'),dry_air:b(fd,'dry_air'),nap_or_sleep:b(fd,'nap_or_sleep'),travel_day:b(fd,'travel_day')},care:{handwash:b(fd,'handwash'),rub_rinse:b(fd,'rub_rinse'),fresh_solution:b(fd,'fresh_solution'),topped_off:b(fd,'topped_off'),case_air_dry:b(fd,'case_air_dry'),water_exposure:b(fd,'water_exposure')},comfort:{dryness_after_hours:n(fd,'dryness_after_hours'),blur:b(fd,'blur'),visible_film:b(fd,'visible_film'),repeated_drops:b(fd,'repeated_drops'),comfort_improves_fresh:b(fd,'comfort_improves_fresh'),pain:b(fd,'pain'),marked_redness:b(fd,'marked_redness'),photophobia:b(fd,'photophobia'),discharge:b(fd,'discharge'),sudden_blur:b(fd,'sudden_blur')},events:{shower:b(fd,'shower'),swim:b(fd,'swim'),hot_tub:b(fd,'hot_tub'),tap_water_rinse:b(fd,'tap_water_rinse'),saliva:b(fd,'saliva'),slept_in_lens:b(fd,'slept_in_lens')}}; const res=await fetch('/api/analyze',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(req)}); const a=await res.json(); const danger=a.state_label.includes('stop')||a.state_label.includes('water'); document.getElementById('result').className='card '+(danger?'danger':''); document.getElementById('result').innerHTML='<h2 class="'+(danger?'boundary':'')+'">'+a.state_label+'</h2><p>'+a.confidence+'</p>'+Object.entries(a.scores).map(([k,v])=>'<label>'+k.replaceAll('_',' ')+'</label><div class=score><span style="width:'+v+'%"></span></div>').join('')+'<h3>Evidence</h3><ul>'+a.evidence.map(x=>'<li>'+x+'</li>').join('')+'</ul><h3>Conservative next steps</h3><ul>'+a.conservative_next_steps.map(x=>'<li>'+x+'</li>').join('')+'</ul><h3>Care packet</h3><pre>'+JSON.stringify(a.care_packet,null,2)+'</pre>';});
</script></body></html>`

func routes() http.Handler {
	mux := http.NewServeMux()
	tpl := template.Must(template.New("page").Parse(page))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { _ = tpl.Execute(w, nil) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("GET /api/sample", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, lensara.SampleRequest()) })
	mux.HandleFunc("POST /api/analyze", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var req lensara.AssessmentRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, lensara.Assess(req))
	})
	mux.HandleFunc("POST /api/report", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var req lensara.AssessmentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		a := lensara.Assess(req)
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		fmt.Fprintf(w, "# Lensara care packet\n\nState: **%s**\n\n%s\n\n## Evidence\n", a.StateLabel, a.CarePacket.BoundaryNotice)
		for _, e := range a.Evidence {
			fmt.Fprintf(w, "- %s\n", e)
		}
		fmt.Fprintf(w, "\n## Next steps\n")
		for _, s := range a.NextSteps {
			fmt.Fprintf(w, "- %s\n", s)
		}
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func main() {
	addr := flag.String("addr", envDefault("ADDR", ":8080"), "HTTP address, e.g. 127.0.0.1:9881")
	sample := flag.Bool("sample", false, "print sample JSON and exit")
	flag.Parse()
	if *sample {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(lensara.SampleRequest())
		return
	}
	if !strings.Contains(*addr, ":") {
		*addr = ":" + *addr
	}
	log.Printf("Lensara listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, routes()))
}

func envDefault(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	if k == "ADDR" && os.Getenv("PORT") != "" {
		return ":" + os.Getenv("PORT")
	}
	return d
}
