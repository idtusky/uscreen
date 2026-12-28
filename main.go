package main

import (
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"

	"uscreen/internal/deviceid"
	"uscreen/internal/license"
)

// Domain is one of the business areas the showcase presents, shown as a
// glass orb on the screen and opened as a detail page.
type Domain struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	En         string   `json:"en"`
	Tag        string   `json:"tag"`
	Summary    string   `json:"summary"`
	Highlights []string `json:"highlights"`
	Images     []string `json:"images"`
	Video      string   `json:"video"`
}

// Overview is the headline of the screen and the news its ticker scrolls.
type Overview struct {
	Brand    string   `json:"brand"`
	Title    string   `json:"title"`
	Subtitle string   `json:"subtitle"`
	News     []string `json:"news"`
}

// Pulse is the live data the page refreshes every second.
type Pulse struct {
	Clock  string  `json:"clock"`
	Date   string  `json:"date"`
	Online int     `json:"online"`
	Visits int     `json:"visits"`
	Sync   float64 `json:"sync"`
}

// Showcase is callable from the page. `mygo generate` turns its methods into
// typed TypeScript functions in src/mygo.ts.
type Showcase struct{}

// Overview returns the screen's headline and its ticker.
func (Showcase) Overview() Overview {
	return Overview{
		Brand:    "USCREEN",
		Title:    "启航 · 五大业务领域",
		Subtitle: "构建贯通协同、执行有力的现代企业体系",
		News: []string{
			"集团数字展厅正式启用，五大业务领域全景呈现",
			"智能制造产线完成第 1000 万件产品下线",
			"绿色能源装机容量同比增长 28%",
			"全球贸易网络覆盖 60 个国家和地区",
			"创新研发投入强度连续三年保持两位数增长",
		},
	}
}

// Domains returns the five areas, with their detail pages' text and media.
func (Showcase) Domains() []Domain {
	return []Domain{
		{
			ID:      "intelligent",
			Title:   "智能制造",
			En:      "INTELLIGENT MANUFACTURING",
			Tag:     "三位一体",
			Summary: "以智能产线为底座，贯通研发、制造与交付，让每一次生产都可感知、可追溯、可优化。",
			Highlights: []string{
				"全流程数字孪生，实时映射产线状态",
				"柔性排程与工艺参数自适应调优",
				"从原料到交付的质量数据全链追溯",
			},
			Images: []string{"/media/d1-1.svg", "/media/d1-2.svg"},
			Video:  "/media/showcase.mp4",
		},
		{
			ID:      "green",
			Title:   "绿色能源",
			En:      "GREEN ENERGY",
			Tag:     "链上协同",
			Summary: "从清洁发电到智慧储能，构建源网荷储一体化体系，让每一度电都流向更需要的地方。",
			Highlights: []string{
				"风光储多能互补，区域能源协同调度",
				"碳排放全景监测与绿色供应链核算",
				"储能站云端运维，故障提前预警",
			},
			Images: []string{"/media/d2-1.svg", "/media/d2-2.svg"},
			Video:  "/media/showcase.mp4",
		},
		{
			ID:      "digital",
			Title:   "数字服务",
			En:      "DIGITAL SERVICE",
			Tag:     "动态编组",
			Summary: "以数据中台连接业务与服务，用统一的数字底座快速响应客户需求，持续迭代体验。",
			Highlights: []string{
				"一云多端，服务能力按需动态编组",
				"客户旅程全触点数字化运营",
				"数据资产治理与安全合规并重",
			},
			Images: []string{"/media/d3-1.svg", "/media/d3-2.svg"},
			Video:  "/media/showcase.mp4",
		},
		{
			ID:      "trade",
			Title:   "全球贸易",
			En:      "GLOBAL TRADE",
			Tag:     "项目牵引",
			Summary: "覆盖 60 个国家和地区的贸易网络，以项目为牵引组织资源，让交付跨越时区与语言。",
			Highlights: []string{
				"端到端跨境履约，订单全程可视化",
				"多币种结算与全局供应链风控",
				"本地化服务团队与合作伙伴网络",
			},
			Images: []string{"/media/d4-1.svg", "/media/d4-2.svg"},
			Video:  "/media/showcase.mp4",
		},
		{
			ID:      "innovation",
			Title:   "创新研发",
			En:      "INNOVATION & R&D",
			Tag:     "先锋团队",
			Summary: "以研究院为核心，联合高校与产业链伙伴，把前沿技术持续转化为可落地的产品能力。",
			Highlights: []string{
				"三大研究院与联合实验室协同攻关",
				"专利与技术标准双轮驱动",
				"从概念验证到规模化的创新管道",
			},
			Images: []string{"/media/d5-1.svg", "/media/d5-2.svg"},
			Video:  "/media/showcase.mp4",
		},
	}
}

// Now returns the live data once, for the page's first paint.
func (Showcase) Now() Pulse { return makePulse(appStart) }

// Quit closes the showcase. The page calls it after a deliberate gesture
// (Esc twice, away from a detail page), never by accident.
func (Showcase) Quit() { mygo.App.Quit() }

// PulseTick is pushed to the page every second: the screen's clock, its
// live counters, and the sync rate of the show.
var PulseTick = mygo.NewEvent[Pulse]("pulse")

var appStart = time.Now()

func makePulse(start time.Time) Pulse {
	now := time.Now()
	s := now.Sub(start).Seconds()
	return Pulse{
		Clock:  now.Format("15:04:05"),
		Date:   now.Format("2006年01月02日") + " · " + weekdayCN(now.Weekday()),
		Online: 1260 + int(48*math.Sin(s/11)) + int(18*math.Sin(s/3.1)),
		Visits: 38214 + int(s*1.6),
		Sync:   99.95 - 0.04*math.Abs(math.Sin(s/7)),
	}
}

func weekdayCN(d time.Weekday) string {
	return [...]string{"星期日", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}[d]
}

// Licensing exposes the verified license to the page (a badge in the corner),
// and LicenseStatus pushes changes. Both are bound like any other backend
// method/event.
type Licensing struct{ status license.Status }

// Status returns the verified license; the page shows "Licensed" with the
// seat count and expiry.
func (l Licensing) Status() license.Status { return l.status }

// LicenseStatus is emitted when the license state changes (renewal, revoke,
// expiry); kiosks subscribe to update their badge without a full reload.
var LicenseStatus = mygo.NewEvent[license.Status]("license-status")

// ensureLicense runs the startup check. With USCREEN_LICENSE_PUBKEY set
// (plus an activation source: online server or a pre-placed offline file) it
// enforces the license and fails startup on any error. Without the public
// key, licensing is disabled entirely — packaged builds run unlicensed too.
func ensureLicense() (license.Status, error) {
	cfg := license.Config{
		Server:         env("USCREEN_LICENSE_SERVER"),
		LicenseKey:     env("USCREEN_LICENSE_KEY"),
		DeviceID:       deviceid.Machine(),
		DeviceName:     hostname(),
		PublicKey:      env("USCREEN_LICENSE_PUBKEY"),
		StateDir:       env("USCREEN_LICENSE_DIR"),
		ActivationPath: env("USCREEN_LICENSE_ACTIVATION"),
	}
	if cfg.PublicKey == "" {
		// 0.2.0 ships unlicensed for demo distribution: no key configured means
		// the kiosk just runs. Configure USCREEN_LICENSE_PUBKEY plus an
		// activation source (USCREEN_LICENSE_SERVER or
		// USCREEN_LICENSE_ACTIVATION) to enforce licensing again.
		log.Println("license: no public key configured; running unlicensed")
		return license.Status{}, nil
	}
	if cfg.ActivationPath == "" {
		cfg.ActivationPath = defaultActivationPath()
	}

	st, err := license.EnsureValid(cfg)
	if err != nil {
		return license.Status{}, err
	}
	log.Printf("license: %s, device %s, valid until %s", st.LicenseKey, st.DeviceID, st.ValidUntil.Format(time.RFC3339))
	return st, nil
}

// defaultActivationPath picks up an offline activation file shipped beside
// the executable (or in resources/ during development), if one exists.
func defaultActivationPath() string {
	candidates := []string{"resources/activation.json"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "resources", "activation.json"))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func env(key string) string { return os.Getenv(key) }

func hostname() string {
	h, err := os.Hostname()
	if err != nil {
		return ""
	}
	return h
}

func main() {
	st, err := ensureLicense()
	if err != nil {
		log.Fatalf("license check failed: %v", err)
	}

	mygo.Bind(Showcase{})
	mygo.Bind(Licensing{status: st})

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "uscreen · 企业数字展厅",
			Width:           1600,
			Height:          1000,
			FullScreen:      true,
			Frameless:       true,
			BackgroundColor: "#020a17",
			URL:             "/",
			// Kiosk showcase: media autoplays with sound (video loops in the
			// detail panel without a user gesture).
			Page: mygo.PageOptions{Autoplay: mygo.AutoplayAllow},
		})
		go func() {
			t := time.NewTicker(time.Second)
			defer t.Stop()
			for range t.C {
				if PulseTick.Emit(win, makePulse(appStart)) != nil {
					return // the window was closed
				}
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
