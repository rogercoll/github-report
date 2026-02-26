package report

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/rogercoll/github-report/github"
)

type htmlPayload struct {
	User          string             `json:"user"`
	Since         string             `json:"since"`
	Until         string             `json:"until"`
	Contributions []htmlContribution `json:"contributions"`
}

type htmlContribution struct {
	Kind   string `json:"kind"`
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	State  string `json:"state"`
	Body   string `json:"body"`
	Date   string `json:"date"`
}

// ServeHTML starts a local HTTP server that serves an interactive HTML report
// and opens it in the default browser, similar to "go tool pprof -http".
func ServeHTML(user string, tr github.TimeRange, contributions []github.Contribution, addr string) error {
	payload := htmlPayload{
		User:  user,
		Since: tr.Since.Format("Jan 02, 2006"),
		Until: tr.Until.Format("Jan 02, 2006"),
	}
	for _, c := range contributions {
		payload.Contributions = append(payload.Contributions, htmlContribution{
			Kind:   string(c.Kind),
			Repo:   c.Repo,
			Number: c.Number,
			Title:  c.Title,
			URL:    c.URL,
			State:  c.State,
			Body:   c.Body,
			Date:   c.Date.Local().Format("2006-01-02"),
		})
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshaling report data: %w", err)
	}

	page := strings.Replace(htmlTemplate, "__REPORT_DATA__", string(jsonBytes), 1)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listening on %s: %w", addr, err)
	}

	url := fmt.Sprintf("http://%s", ln.Addr())
	fmt.Printf("Serving report at %s\nPress Ctrl+C to stop.\n", url)

	go func() {
		time.Sleep(300 * time.Millisecond)
		openBrowser(url)
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(page))
	})
	return http.Serve(ln, mux)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>GitHub Report</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Barlow+Semi+Condensed:wght@400;500;600;700&display=swap" rel="stylesheet">
<script src="https://unpkg.com/vue@3/dist/vue.global.prod.js"></script>
<script src="https://cdn.jsdelivr.net/npm/chart.js@4"></script>
<style>
*{margin:0;padding:0;box-sizing:border-box;font-family:'Barlow Semi Condensed',sans-serif;outline:0}
html{
  font-size:18px;
  background:radial-gradient(circle at 20% 20%,#f2ede4,#ebe0d0);
  min-height:100vh;
  overflow-y:scroll;
}
body{margin:0;color:#24292f;line-height:1.5}
h1,h2,h3,h4{font-weight:400}
a{color:#0082c8;text-decoration:none}
a:hover{text-decoration:underline}

.container{max-width:1200px;margin:0 auto;padding:40px 30px}
.header{text-align:center;padding:10px 0 36px}
.header h1{font-size:28px}
.header .period{color:#555;font-size:16px;margin-top:4px}
.header .total{font-size:15px;color:#555;margin-top:2px}

.stats{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:28px}
.stat-card{
  background:#fff;
  border-radius:4px;
  box-shadow:0 2px 6px rgba(0,0,0,.08);
  padding:22px 16px;
  text-align:center;
}
.stat-card .count{font-size:38px;font-weight:600;line-height:1.1}
.stat-card .label{color:#666;font-size:14px;margin-top:6px;text-transform:uppercase;letter-spacing:.4px}

.charts{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-bottom:28px}
.chart-card{
  background:#fff;
  border-radius:4px;
  box-shadow:0 2px 6px rgba(0,0,0,.08);
  padding:24px;
}
.chart-card h2{font-size:17px;margin-bottom:14px;color:#24292f}
.chart-card.full{grid-column:1/-1}

.table-card{
  background:#fff;
  border-radius:4px;
  box-shadow:0 2px 6px rgba(0,0,0,.08);
  margin-bottom:16px;
  overflow:hidden;
}
.table-card h2{
  font-size:17px;
  padding:16px 24px;
  border-bottom:1px solid rgba(0,0,0,.08);
}
table{width:100%;border-collapse:collapse}
th,td{padding:10px 24px;text-align:left;font-size:15px}
th{color:#666;font-weight:500;border-bottom:1px solid rgba(0,0,0,.08);background:rgba(0,0,0,.015)}
tr:not(:last-child) td{border-bottom:1px solid rgba(0,0,0,.04)}
tr:hover td{background:rgba(0,0,0,.015)}
.badge{
  display:inline-block;
  padding:2px 10px;
  border-radius:12px;
  font-size:13px;
  font-weight:500;
  white-space:nowrap;
}
.badge-open{background:#dafbe1;color:#1a7f37}
.badge-closed{background:#ffebe9;color:#cf222e}
.badge-merged{background:#fbefff;color:#8250df}
.badge-approved{background:#dafbe1;color:#1a7f37}
.badge-changes_requested{background:#ffebe9;color:#cf222e}
.badge-commented{background:#ddf4ff;color:#0969da}
.body-preview{color:#777;font-size:13px;max-width:340px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.empty{text-align:center;padding:40px;color:#888}
.title-text{color:#24292f}

@media(max-width:900px){
  .stats{grid-template-columns:repeat(2,1fr)}
  .charts{grid-template-columns:1fr}
}
@media(max-width:480px){
  html{padding:0;font-size:16px}
  .container{padding:30px 15px}
  .stat-card .count{font-size:28px}
  th,td{padding:8px 14px;font-size:14px}
}
</style>
</head>
<body>
<div id="app">
  <div class="container">
    <div class="header">
      <h1>GitHub Report for {{user}}</h1>
      <div class="period">{{since}} &mdash; {{until}}</div>
      <div class="total">{{contributions.length}} contributions</div>
    </div>

    <div class="stats">
      <div class="stat-card" v-for="s in statCards" :key="s.label">
        <div class="count" :style="{color:s.color}">{{s.count}}</div>
        <div class="label">{{s.label}}</div>
      </div>
    </div>

    <div class="charts">
      <div class="chart-card">
        <h2>Contributions by Type</h2>
        <canvas ref="typeChart"></canvas>
      </div>
      <div class="chart-card">
        <h2>Top Repositories</h2>
        <canvas ref="repoChart"></canvas>
      </div>
      <div class="chart-card full">
        <h2>Activity Timeline</h2>
        <canvas ref="timelineChart" style="max-height:260px"></canvas>
      </div>
    </div>

    <template v-for="sec in tableSections" :key="sec.kind">
      <div class="table-card">
        <h2>{{sec.title}} ({{sec.items.length}})</h2>
        <table v-if="sec.items.length">
          <thead>
            <tr>
              <th>Repository</th>
              <th>Title</th>
              <th v-if="sec.showState">Status</th>
              <th>Date</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(item,i) in sec.items" :key="i">
              <td>{{item.repo}}{{item.number>0?'#'+item.number:''}}</td>
              <td>
                <a v-if="item.url" :href="item.url" target="_blank" rel="noopener">{{item.title || item.repo+'#'+item.number}}</a>
                <span v-else class="title-text">{{item.title || item.repo+'#'+item.number}}</span>
                <div v-if="item.body" class="body-preview">{{item.body}}</div>
              </td>
              <td v-if="sec.showState">
                <span v-if="item.state" class="badge" :class="'badge-'+item.state.toLowerCase()">{{item.state}}</span>
              </td>
              <td style="white-space:nowrap">{{item.date}}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty">No items</div>
      </div>
    </template>
  </div>
</div>

<script>
const reportData = __REPORT_DATA__;

const KINDS = ['pull_request','issue','review','comment'];
const KIND_LABELS = {pull_request:'Pull Requests',issue:'Issues',review:'Reviews',comment:'Comments'};
const KIND_COLORS = {pull_request:'#54ca76',issue:'#f2637f',review:'#9261f3',comment:'#31a4e6'};

const PALETTE = ['#54ca76','#f5c452','#f2637f','#9261f3','#31a4e6','#55cbcb'];
function colorArray(n){
  const a = [];
  for(let i=0;i<n;i++) a.push(PALETTE[i%PALETTE.length]);
  if(n%PALETTE.length===1 && n>1) a[n-1]=PALETTE[1];
  return a;
}

const legendOpts = ()=>({
  position:window.innerWidth<600?'bottom':'left',
  labels:{
    font:{family:"'Barlow Semi Condensed'",size:window.innerWidth<480?11:12},
    padding:window.innerWidth<480?6:10,
    boxWidth:12,
    usePointStyle:true
  }
});

const {createApp,ref,onMounted} = Vue;

createApp({
  setup(){
    const typeChart = ref(null);
    const repoChart = ref(null);
    const timelineChart = ref(null);

    const d = reportData;
    const contributions = d.contributions || [];

    const countByKind = {};
    for(const c of contributions) countByKind[c.kind]=(countByKind[c.kind]||0)+1;

    const statCards = KINDS.map(k=>({
      label:KIND_LABELS[k], count:countByKind[k]||0, color:KIND_COLORS[k]
    }));

    const tableSections = KINDS
      .map(k=>({
        kind:k,
        title:KIND_LABELS[k],
        showState:k==='pull_request'||k==='issue'||k==='review',
        items:contributions.filter(c=>c.kind===k)
      }))
      .filter(s=>s.items.length>0);

    onMounted(()=>{
      const doughnutOpts = {
        animation:false,
        rotation:-0.40*Math.PI,
        responsive:true,
        maintainAspectRatio:true,
        plugins:{legend:legendOpts()}
      };

      new Chart(typeChart.value,{
        type:'doughnut',
        data:{
          labels:KINDS.map(k=>KIND_LABELS[k]),
          datasets:[{data:KINDS.map(k=>countByKind[k]||0),backgroundColor:KINDS.map(k=>KIND_COLORS[k])}]
        },
        options:doughnutOpts
      });

      const repoCounts={};
      for(const c of contributions) repoCounts[c.repo]=(repoCounts[c.repo]||0)+1;
      const topRepos=Object.entries(repoCounts).sort((a,b)=>b[1]-a[1]).slice(0,10);
      const repoColors = colorArray(topRepos.length);
      repoColors.push(...repoColors.splice(0,2));

      new Chart(repoChart.value,{
        type:'doughnut',
        data:{
          labels:topRepos.map(r=>r[0]),
          datasets:[{data:topRepos.map(r=>r[1]),backgroundColor:repoColors}]
        },
        options:doughnutOpts
      });

      const dayCounts={};
      for(const c of contributions) dayCounts[c.date]=(dayCounts[c.date]||0)+1;
      const days=Object.keys(dayCounts).sort();
      new Chart(timelineChart.value,{
        type:'bar',
        data:{
          labels:days,
          datasets:[{label:'Contributions',data:days.map(dd=>dayCounts[dd]),backgroundColor:'#31a4e6',borderRadius:3,maxBarThickness:40}]
        },
        options:{
          animation:false,
          responsive:true,
          maintainAspectRatio:false,
          plugins:{legend:{display:false}},
          scales:{
            y:{beginAtZero:true,ticks:{stepSize:1,precision:0,font:{family:"'Barlow Semi Condensed'"}}},
            x:{grid:{display:false},ticks:{font:{family:"'Barlow Semi Condensed'"}}}
          }
        }
      });
    });

    return{
      user:d.user, since:d.since, until:d.until, contributions,
      statCards, tableSections, typeChart, repoChart, timelineChart
    };
  }
}).mount('#app');
</script>
</body>
</html>`
