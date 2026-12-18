package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
)

const port = 15920
const demoJSON = `{
  "referenceDate": "2026-12-18",
  "items": [
    {
      "label": "Seat and venue",
      "amount": 1200,
      "weight": 5,
      "done": true,
      "flag": false,
      "days": 0,
      "group": "process"
    },
    {
      "label": "Arbitration rules named",
      "amount": 0,
      "weight": 5,
      "done": true,
      "flag": false,
      "days": 0,
      "group": "process"
    },
    {
      "label": "Number of arbitrators",
      "amount": 3000,
      "weight": 4,
      "done": false,
      "flag": true,
      "days": 0,
      "group": "panel"
    },
    {
      "label": "Language of proceedings",
      "amount": 800,
      "weight": 3,
      "done": false,
      "flag": false,
      "days": 0,
      "group": "process"
    },
    {
      "label": "Appeal limits explained",
      "amount": 0,
      "weight": 4,
      "done": true,
      "flag": true,
      "days": 0,
      "group": "rights"
    },
    {
      "label": "Cost sharing between parties",
      "amount": 2500,
      "weight": 5,
      "done": false,
      "flag": true,
      "days": 0,
      "group": "costs"
    },
    {
      "label": "Confidentiality",
      "amount": 0,
      "weight": 2,
      "done": true,
      "flag": false,
      "days": 0,
      "group": "process"
    },
    {
      "label": "Emergency relief carve-out",
      "amount": 1500,
      "weight": 3,
      "done": false,
      "flag": true,
      "days": 0,
      "group": "rights"
    }
  ]
}
`

type Item struct {
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
	Weight float64 `json:"weight"`
	Done   bool    `json:"done"`
	Flag   bool    `json:"flag"`
	Days   int     `json:"days"`
	Group  string  `json:"group"`
}
type Input struct {
	ReferenceDate string `json:"referenceDate"`
	Items         []Item `json:"items"`
}
type Summary struct {
	Score    int      `json:"score"`
	Total    float64  `json:"total"`
	Done     int      `json:"done"`
	Flagged  int      `json:"flagged"`
	Overdue  int      `json:"overdue"`
	Items    []Item   `json:"items"`
	Insights []string `json:"insights"`
}

func analyze(in Input) Summary {
	var tw, dw, total, flagAmt float64
	s := Summary{Items: in.Items}
	for _, it := range in.Items {
		tw += it.Weight
		total += it.Amount
		if it.Done { dw += it.Weight; s.Done++ }
		if it.Flag { s.Flagged++; flagAmt += it.Amount }
		if !it.Done && it.Days < 0 { s.Overdue++ }
		if !it.Done && it.Weight >= 4 {
			s.Insights = append(s.Insights, fmt.Sprintf("High-priority gap: %s (not defined).", it.Label))
		}
		if !it.Done && it.Days < 0 {
			s.Insights = append(s.Insights, fmt.Sprintf("Overdue by %d day(s): %s.", -it.Days, it.Label))
		}
	}
	if tw > 0 { s.Score = int(math.Round(100 * dw / tw)) }
	s.Total = total
	share := 0
	if total > 0 { share = int(math.Round(100 * flagAmt / total)) }
	s.Insights = append(s.Insights, fmt.Sprintf("Risk / attention items: %d of %d, %d%% of the total USD.", s.Flagged, len(in.Items), share))
	switch {
	case s.Score >= 80:
		s.Insights = append(s.Insights, "Readiness is high; review the flagged items once more before acting.")
	case s.Score >= 50:
		s.Insights = append(s.Insights, "Partly ready; close the high-priority gaps first.")
	default:
		s.Insights = append(s.Insights, "Early stage; work through the highest-weight items first.")
	}
	return s
}

func demoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(demoJSON), &in)
	return in
}

func demoText() string {
	in := demoInput()
	s := analyze(in)
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 1592 — Arbitration Explainer (demo, 2026-12-18)\n")
	fmt.Fprintf(&b, "score %d/100 · items %d · total %.2f USD · done %d/%d · flagged %d · overdue %d\n", s.Score, len(in.Items), s.Total, s.Done, len(in.Items), s.Flagged, s.Overdue)
	for _, it := range in.Items {
		st := "not defined"
		if it.Done { st = "defined in clause" }
		fl := ""
		if it.Flag { fl = " · risk / attention" }
		fmt.Fprintf(&b, "- %s %.2f USD %s%s\n", it.Label, it.Amount, st, fl)
	}
	for _, x := range s.Insights { fmt.Fprintf(&b, "insight: %s\n", x) }
	return strings.TrimRight(b.String(), "\n")
}

func graficoSVG() string {
	in := demoInput()
	mx := 1.0
	for _, it := range in.Items { if it.Amount > mx { mx = it.Amount } }
	var b strings.Builder
	h := 70 + len(in.Items)*34
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="920" height="%d" viewBox="0 0 920 %d"><rect width="920" height="%d" fill="#0b0f14"/><text x="16" y="32" fill="#a78bfa" font-size="20" font-family="sans-serif">ARA 1592 — Arbitration Explainer (demo)</text>`, h, h, h)
	for i, it := range in.Items {
		w := int(520 * it.Amount / mx)
		y := 54 + i*34
		fmt.Fprintf(&b, `<text x="16" y="%d" fill="#dbe4ee" font-size="13" font-family="sans-serif">%s</text><rect x="300" y="%d" width="%d" height="18" rx="6" fill="#a78bfa"/><text x="%d" y="%d" fill="#dbe4ee" font-size="13" font-family="sans-serif">%.2f</text>`, y+15, it.Label, y, w, 308+w, y+15, it.Amount)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1592 — Arbitration Explainer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,serif;background:radial-gradient(900px 500px at 80% -10%,#a78bfa33,#0b0f14 60%);color:#e8edf2}
main{max-width:900px;margin:0 auto;padding:28px 18px 48px}
.glass{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:22px;backdrop-filter:blur(10px);padding:22px;box-shadow:0 18px 50px rgba(0,0,0,.45)}
h1{font-size:clamp(28px,5vw,46px);margin:.2em 0;color:#a78bfa} .sub{color:#b9c4d0;line-height:1.55}
.pills{display:flex;flex-wrap:wrap;gap:8px;margin:14px 0}button{border:1px solid #a78bfa;background:transparent;color:#e8edf2;border-radius:999px;padding:8px 16px;cursor:pointer;font:inherit}
button.on{background:#a78bfa;color:#0b0f14;font-weight:700} .grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:16px 0}
.card{background:rgba(255,255,255,.05);border:1px solid rgba(255,255,255,.12);border-radius:18px;padding:16px} .big{font-size:40px;color:#a78bfa;font-weight:700}
table{width:100%;border-collapse:collapse}td,th{padding:9px 8px;border-bottom:1px solid rgba(255,255,255,.1);text-align:left;overflow-wrap:anywhere}
.hero{position:relative;height:120px;margin:10px 0 4px}
.notebook .rule{height:26px;border-bottom:1px solid #a78bfa66} .notebook .candle{position:absolute;right:34px;top:8px;width:14px;height:64px;background:linear-gradient(#a78bfa,transparent);border-radius:8px;box-shadow:0 0 34px #a78bfa}
.garden{display:grid;grid-template-columns:repeat(4,1fr);gap:10px} .garden i{border:1px solid #a78bfa88;border-radius:14px 14px 4px 4px;background:linear-gradient(180deg,#a78bfa2b,transparent)}
.door{display:flex;gap:14px;align-items:flex-end;justify-content:center} .door .arch{width:110px;height:112px;border:3px solid #a78bfa;border-bottom:none;border-radius:60px 60px 0 0} .door .col{width:22px;height:96px;background:linear-gradient(#a78bfa99,transparent);border-radius:6px}
.chairs{display:flex;align-items:center;justify-content:center;gap:26px} .chair{width:74px;height:92px;border:3px solid #a78bfa;border-radius:16px 16px 6px 6px} .chair.right{transform:scaleX(-1)} .table{width:150px;height:16px;background:#a78bfa;border-radius:999px;box-shadow:0 0 26px #a78bfa88}
.scale .beam{position:absolute;left:12%;right:12%;top:26px;height:5px;background:#a78bfa;transform:rotate(-4deg);border-radius:4px} .scale .post{position:absolute;left:50%;top:26px;width:5px;height:82px;background:#a78bfa} .pan{position:absolute;top:58px;width:96px;height:34px;border:3px solid #a78bfa;border-top:none;border-radius:0 0 60px 60px} .pan.left{left:8%} .pan.right{right:8%}
.timeline{display:flex;align-items:center;justify-content:space-between} .timeline:before{content:"";position:absolute;left:4%;right:4%;top:50%;height:4px;background:linear-gradient(90deg,#a78bfa,transparent)} .timeline span{width:26px;height:26px;border-radius:50%;background:#0b0f14;border:4px solid #a78bfa;z-index:1}
.small{color:#93a3b4;font-size:14px;line-height:1.55} @media(max-width:560px){.big{font-size:30px}td,th{padding:7px 4px}}
</style></head><body><main>
<div class="pills" role="group" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
<button id="run"></button></div>
<section class="glass"><div class="small" id="local"></div><h1 id="title"></h1><p class="sub" id="subtitle"></p>
<div class="hero scale"><div class="beam"></div><div class="pan left"></div><div class="pan right"></div><div class="post"></div></div>
<div class="grid" id="cards"></div>
<h2 id="itemsH"></h2><div style="overflow-x:auto"><table><thead><tr><th id="thItem"></th><th id="thAmount"></th><th id="thStatus"></th></tr></thead><tbody id="rows"></tbody></table></div>
<h2 id="insightsH"></h2><ul id="insights"></ul>
<p class="small" id="disclaimer"></p></section></main>
<script>
const I18N = {
en: {"title": "ARA 1592 — Arbitration Explainer", "subtitle": "Read an arbitration clause feature by feature: what it defines, what it leaves open, and where the cost and appeal risks sit.", "amount": "Est. cost impact", "disclaimer": "Honest limits: this tool only organizes information you provide. It is not legal advice and does not replace a lawyer, public defender, court, mediator, arbitrator, consumer-protection body, funeral or cemetery regulator, or any other qualified professional or official body. Rules, fees, rights and deadlines vary by place and change over time — confirm everything with the competent authority or a qualified professional before acting.", "run": "Run demo", "score": "Score", "total": "Total", "done": "Done", "flagged": "Flagged", "overdue": "Overdue", "items": "Items", "item": "Item", "status": "Status", "insights": "Insights", "local": "Local only · 127.0.0.1", "ready": "Ready", "todo": "Pending"},
pt: {"title": "ARA 1592 — Arbitration Explainer", "subtitle": "Leia uma cláusula de arbitragem item a item: o que ela define, o que deixa em aberto e onde estão os riscos de custo e de recurso.", "amount": "Impacto de custo est.", "disclaimer": "Limites honestos: esta ferramenta só organiza as informações que você fornece. Não é aconselhamento jurídico e não substitui advogado, defensor público, tribunal, mediador, árbitro, órgão de defesa do consumidor, regulador funerário ou de cemitérios, nem qualquer outro profissional qualificado ou órgão oficial. Regras, taxas, direitos e prazos variam por lugar e mudam com o tempo — confirme tudo com a autoridade competente ou um profissional qualificado antes de agir.", "run": "Executar demo", "score": "Pontuação", "total": "Total", "done": "Concluídos", "flagged": "Sinalizados", "overdue": "Atrasados", "items": "Itens", "item": "Item", "status": "Situação", "insights": "Observações", "local": "Somente local · 127.0.0.1", "ready": "Pronto", "todo": "Pendente"},
es: {"title": "ARA 1592 — Arbitration Explainer", "subtitle": "Lea una cláusula de arbitraje punto por punto: qué define, qué deja abierto y dónde están los riesgos de costo y de apelación.", "amount": "Impacto de costo est.", "disclaimer": "Límites honestos: esta herramienta solo organiza la información que usted proporciona. No es asesoramiento legal y no sustituye a un abogado, defensor público, tribunal, mediador, árbitro, organismo de protección al consumidor, regulador funerario o de cementerios, ni a ningún otro profesional cualificado u organismo oficial. Las reglas, tarifas, derechos y plazos varían según el lugar y cambian con el tiempo: confirme todo con la autoridad competente o un profesional cualificado antes de actuar.", "run": "Ejecutar demo", "score": "Puntuación", "total": "Total", "done": "Completados", "flagged": "Marcados", "overdue": "Vencidos", "items": "Elementos", "item": "Elemento", "status": "Estado", "insights": "Observaciones", "local": "Solo local · 127.0.0.1", "ready": "Listo", "todo": "Pendiente"}
};
let lang = localStorage.getItem("ara1592-lang") || "en"; if(!I18N[lang]) lang="en";
let data=null;
function t(k){return I18N[lang][k]}
function render(){
 document.documentElement.lang = lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 for(const [id,k] of [["title","title"],["subtitle","subtitle"],["run","run"],["local","local"],["itemsH","items"],["thItem","item"],["thAmount","amount"],["thStatus","status"],["insightsH","insights"],["disclaimer","disclaimer"]]) document.getElementById(id).textContent=t(k);
 if(!data) return;
 const cards=[[t("score"),data.score+"/100"],[t("total"),data.total.toFixed(2)+" USD"],[t("done"),data.done+"/"+data.items.length],[t("flagged"),data.flagged],[t("overdue"),data.overdue]];
 document.getElementById("cards").innerHTML=cards.map(c=>'<div class="card"><div class="small">'+c[0]+'</div><div class="big">'+c[1]+'</div></div>').join("");
 document.getElementById("rows").innerHTML=data.items.map(i=>"<tr><td>"+i.label+"</td><td>"+i.amount.toFixed(2)+"</td><td>"+(i.done?t("ready"):t("todo"))+(i.flag?" · ⚑":"")+"</td></tr>").join("");
 document.getElementById("insights").innerHTML=data.insights.map(x=>"<li>"+x+"</li>").join("");
}
async function load(){ data=await (await fetch("/api/demo")).json(); render(); }
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1592-lang",lang);render();});
document.getElementById("run").onclick=load; render(); load();
</script></body></html>
`

func serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1592","porta":%d}`, port)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(analyze(demoInput()))
	})
	mux.HandleFunc("/api/explain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil { http.Error(w, err.Error(), 400); return }
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(analyze(in))
	})
	fmt.Printf("ARA 1592 at http://127.0.0.1:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	_ = sort.StringSlice{}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1592 1.0.0")
	case "demo":
		fmt.Println(demoText())
	case "explain":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1592 explain <file.json>"); os.Exit(2) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(data, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		out, _ := json.MarshalIndent(analyze(in), "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		} else { fmt.Print(graficoSVG()) }
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		os.Exit(2)
	}
}
