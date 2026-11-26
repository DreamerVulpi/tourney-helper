package widget

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"context"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/handler"
	"github.com/dreamervulpi/tourney-helper/internal/widgets/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

const (
	WAILS_LOCALHOST1 = "http://wails.localhost:34115"
	WAILS_LOCALHOST2 = "http://localhost:34115"
	// Production Wails serves the frontend from http://wails.localhost
	// (without a port) on Windows.
	WAILS_PROD       = "http://wails.localhost"
	WAILS_PROD_HTTPS = "https://wails.localhost"
	LOCALHOST        = "http://localhost:8080"
	OTHER_LOCALHOST  = "http://127.0.0.1:8080"
)

type Server struct {
	httpServer      *http.Server
	router          *gin.Engine
	bracket         *handler.Handler
	scoreboard      *handler.ScoreboardHandler
	electronicQueue *handler.ElectronicQueueHandler

	mu                sync.RWMutex
	baseURL           string
	language          string
	widgetsStore      *WidgetsConfigStore
	participantSearch func(search string, limit, offset int) (PanelParticipantSearch, error)
	panelSecurity     config.PanelSecurityCfg

	authMu       sync.Mutex
	authAttempts map[string]*panelAuthAttempt
	localIPs     map[string]struct{}
}

func NewServer() *Server {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			WAILS_LOCALHOST1,
			WAILS_LOCALHOST2,
			WAILS_PROD,
			WAILS_PROD_HTTPS,
			LOCALHOST,
			OTHER_LOCALHOST,
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	server := &Server{
		router:          r,
		bracket:         handler.NewHandler(),
		scoreboard:      handler.NewScoreboardHandler(),
		electronicQueue: handler.NewElectronicQueueHandler(),
		authAttempts:    map[string]*panelAuthAttempt{},
		localIPs:        localInterfaceIPSet(),
	}

	server.registerRoutes()

	return server
}

func (s *Server) Start(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	srv := &http.Server{Handler: s.router}

	s.mu.Lock()
	s.httpServer = srv
	s.baseURL = baseURLFromListener(ln)
	s.mu.Unlock()

	return srv.Serve(ln)
}

// StartAsync синхронно создаёт HTTP-сервер и запускает прослушивание в фоне.
// Возвращает канал с результатом Serve.
func (s *Server) StartAsync(addr string) (<-chan error, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	srv := &http.Server{Handler: s.router}

	s.mu.Lock()
	s.httpServer = srv
	s.baseURL = baseURLFromListener(ln)
	s.mu.Unlock()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	return errCh, nil
}

// BaseURL returns the URL the widget server is actually listening on.
func (s *Server) BaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

func (s *Server) SetLanguage(language string) {
	language = strings.ToLower(strings.TrimSpace(language))
	if language != "ru" && language != "en" {
		language = ""
	}

	s.mu.Lock()
	s.language = language
	s.mu.Unlock()

	s.electronicQueue.SetLanguage(language)
}

func (s *Server) SetPanelSecurityConfig(cfg config.PanelSecurityCfg) {
	s.mu.Lock()
	s.panelSecurity = cfg
	s.mu.Unlock()
}

func (s *Server) panelSecurityConfig() config.PanelSecurityCfg {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.panelSecurity
}

func (s *Server) Language() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.language
}

func baseURLFromListener(ln net.Listener) string {
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return ""
	}

	host := localNetworkIP()
	if host == "" {
		host = "127.0.0.1"
	}

	return "http://" + net.JoinHostPort(host, port)
}

func localNetworkIP() string {
	routeIP := localRouteIP()

	interfaces, err := net.Interfaces()
	if err == nil {
		best := ""
		bestScore := -1

		for _, iface := range interfaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			if isVirtualInterfaceName(iface.Name) {
				continue
			}

			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}

			for _, addr := range addrs {
				ipNet, ok := addr.(*net.IPNet)
				if !ok || !isLANIP(ipNet.IP) {
					continue
				}

				score := lanIPScore(iface.Name, ipNet.IP, routeIP)
				if score > bestScore {
					best = ipNet.IP.String()
					bestScore = score
				}
			}
		}

		if best != "" {
			return best
		}
	}

	// If no physical interface was found, fall back to any private address
	// (for example, a single virtual adapter network).
	addrs, err := net.InterfaceAddrs()
	if err == nil {
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if ok && isLANIP(ipNet.IP) {
				return ipNet.IP.String()
			}
		}
	}

	if routeIP != nil && isLANIP(routeIP) {
		return routeIP.String()
	}

	return ""
}

func localRouteIP() net.IP {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return nil
	}
	defer conn.Close()

	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil
	}

	return addr.IP
}

func lanIPScore(name string, ip net.IP, routeIP net.IP) int {
	ip4 := ip.To4()
	if ip4 == nil {
		return 0
	}

	score := 0
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		score += 30
	case ip4[0] == 10:
		score += 20
	case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
		score += 10
	}

	lowerName := strings.ToLower(name)
	if strings.Contains(lowerName, "ethernet") {
		score += 6
	}
	if strings.Contains(lowerName, "wi-fi") ||
		strings.Contains(lowerName, "wifi") ||
		strings.Contains(lowerName, "wlan") ||
		strings.Contains(lowerName, "wireless") {
		score += 5
	}
	if routeIP != nil && ip.Equal(routeIP) {
		score += 4
	}

	return score
}

func isVirtualInterfaceName(name string) bool {
	lowerName := strings.ToLower(name)
	for _, marker := range []string{
		"warp",
		"vethernet",
		"hyper-v",
		"vmware",
		"virtualbox",
		"vbox",
		"docker",
		"wsl",
		"tailscale",
		"zerotier",
		"wireguard",
		"openvpn",
		"vpn",
		"tap",
		"tun",
		"teredo",
		"isatap",
		"bluetooth",
	} {
		if strings.Contains(lowerName, marker) {
			return true
		}
	}
	return false
}

func isLANIP(ip net.IP) bool {
	if ip == nil || ip.IsLoopback() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsMulticast() {
		return false
	}

	return ip.To4() != nil && ip.IsPrivate()
}

func (s *Server) Stop(ctx context.Context) error {
	s.mu.RLock()
	srv := s.httpServer
	s.mu.RUnlock()

	if srv == nil {
		return nil
	}

	return srv.Shutdown(ctx)
}

func (s *Server) SetBracketService(bracketService *service.BracketService) {
	s.bracket.SetBracketService(bracketService)
}

func (s *Server) SetBracketActive(active bool) {
	s.bracket.SetActive(active)
}

func (s *Server) SetBracketState(state config.WidgetBracket) {
	s.bracket.SetBracketState(state)
}

func (s *Server) SetBracketLanguage(lang string) {
	s.bracket.SetBracketLanguage(lang)
}

func (s *Server) SetScoreboardService(scoreboardService *service.ScoreboardService) {
	s.scoreboard.SetScoreboardService(scoreboardService)
}

func (s *Server) SetScoreboardActive(active bool) {
	s.scoreboard.SetActive(active)
}

func (s *Server) SetScoreboardState(state config.WidgetScoreboard) {
	s.scoreboard.SetState(state)
}

func (s *Server) GetScoreboardState() config.WidgetScoreboard {
	return s.scoreboard.GetState()
}

func (s *Server) BumpScoreboardAssetsVersion() {
	s.scoreboard.BumpAssetsVersion()
}

func (s *Server) SetElectronicQueueService(service *service.ElectronicQueueService) {
	s.electronicQueue.SetService(service)
}

func (s *Server) SetElectronicQueueActive(active bool) {
	s.electronicQueue.SetActive(active)
}

func (s *Server) SetElectronicQueueState(state config.WidgetElectronicQueue) {
	s.electronicQueue.SetState(state)
}

func (s *Server) UpdateElectronicQueueConfig(state config.WidgetElectronicQueue) {
	s.electronicQueue.UpdateConfig(state)
}

func (s *Server) SetElectronicQueuePaused(paused bool) {
	s.electronicQueue.SetPaused(paused)
}
