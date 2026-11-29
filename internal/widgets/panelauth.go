package widget

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/dreamervulpi/tourney-helper/config"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	panelCookieTTL = 30 * 24 * time.Hour
	panelCookieFmt = "th_panel_%s"
)

type panelAuthAttempt struct {
	Failures  int
	Level     int
	LockUntil time.Time
	LastSeen  time.Time
}

type panelTokenPayload struct {
	Kind    string `json:"k"`
	Version int    `json:"v"`
	Expires int64  `json:"e"`
}

func localInterfaceIPSet() map[string]struct{} {
	result := map[string]struct{}{
		"127.0.0.1": {},
		"::1":       {},
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return result
	}
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP == nil {
				continue
			}
			result[ipNet.IP.String()] = struct{}{}
		}
	}
	return result
}

func remoteIP(request *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(request.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(request.RemoteAddr)
	}
	host = strings.Trim(host, "[]")
	host = strings.Split(host, "%")[0]
	if parsed := net.ParseIP(host); parsed != nil {
		if v4 := parsed.To4(); v4 != nil {
			return v4.String()
		}
		return parsed.String()
	}
	return host
}

func (s *Server) isLocalIP(ip string) bool {
	if parsed := net.ParseIP(ip); parsed != nil && parsed.IsLoopback() {
		return true
	}
	_, ok := s.localIPs[ip]
	return ok
}

var localWritePaths = map[string]struct{}{
	"/widgets/scoreboard/state":       {},
	"/widgets/bracket/flags":          {},
	"/widgets/electronic-queue/state": {},
	"/widgets/electronic-queue/pause": {},
}

func (s *Server) localWriteOnly(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
		c.Next()
		return
	}
	if _, guarded := localWritePaths[c.Request.URL.Path]; !guarded {
		c.Next()
		return
	}
	ip := remoteIP(c.Request)
	if !s.isLocalIP(ip) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "local access only"})
		return
	}
	c.Next()
}

func panelWidgetKind(widget string) string {
	switch strings.TrimSpace(widget) {
	case "q":
		return "queue"
	case "s":
		return "scoreboard"
	case "b":
		return "bracket"
	default:
		return ""
	}
}

func (s *Server) panelPasswordSettings(widget string) (config.PanelPasswordSettings, string, bool) {
	cfg := s.panelSecurityConfig()
	var entry config.PanelPasswordSettings
	switch panelWidgetKind(widget) {
	case "queue":
		entry = cfg.Queue
	case "scoreboard":
		entry = cfg.Scoreboard
	case "bracket":
		entry = cfg.Bracket
	default:
		return config.PanelPasswordSettings{}, "", false
	}
	required := entry.Enabled && strings.TrimSpace(entry.Hash) != ""
	return entry, cfg.Secret, required
}

func panelCookieName(widget string) string {
	return fmt.Sprintf(panelCookieFmt, strings.TrimSpace(widget))
}

func signPanelToken(secret, widget string, version int, expires time.Time) string {
	payload := panelTokenPayload{
		Kind:    strings.TrimSpace(widget),
		Version: version,
		Expires: expires.Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(raw)
	signature := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func verifyPanelToken(secret, widget, token string, version int, now time.Time) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || strings.TrimSpace(secret) == "" {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(raw)
	expected := mac.Sum(nil)
	if subtle.ConstantTimeCompare(signature, expected) != 1 {
		return false
	}
	var payload panelTokenPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	if payload.Kind != strings.TrimSpace(widget) || payload.Version != version {
		return false
	}
	return now.Before(time.Unix(payload.Expires, 0))
}

func (s *Server) panelAuthorized(c *gin.Context, widget string) bool {
	entry, secret, required := s.panelPasswordSettings(widget)
	if !required {
		return true
	}
	value, err := c.Cookie(panelCookieName(widget))
	if err != nil || value == "" {
		return false
	}
	return verifyPanelToken(secret, widget, value, entry.Version, time.Now())
}

func (s *Server) requirePanelAuth(widget string) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, _, required := s.panelPasswordSettings(widget)
		if !required || s.panelAuthorized(c, widget) {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "auth_required"})
	}
}

func (s *Server) setPanelAuthCookie(c *gin.Context, widget string, version int, secret string) {
	expires := time.Now().Add(panelCookieTTL)
	token := signPanelToken(secret, widget, version, expires)
	if token == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     panelCookieName(widget),
		Value:    token,
		Path:     "/p/" + strings.TrimSpace(widget),
		MaxAge:   int(panelCookieTTL / time.Second),
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   c.Request.TLS != nil,
	})
}

func panelPINValid(pin string) bool {
	if len(pin) != 4 {
		return false
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (s *Server) handlePanelAuth(c *gin.Context) {
	widget := strings.TrimSpace(c.Param("widget"))
	if !s.panelWidgetAvailable(widget) {
		c.Status(http.StatusNotFound)
		return
	}
	entry, secret, required := s.panelPasswordSettings(widget)
	if !required {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}

	var request struct {
		Pin string `json:"pin"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	pin := strings.TrimSpace(request.Pin)
	if !panelPINValid(pin) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_pin_format"})
		return
	}

	key := panelWidgetKind(widget) + "|" + remoteIP(c.Request)
	now := time.Now()

	s.authMu.Lock()
	attempt := s.authAttempts[key]
	if attempt != nil && now.Before(attempt.LockUntil) {
		retry := int(math.Ceil(attempt.LockUntil.Sub(now).Seconds()))
		s.authMu.Unlock()
		c.Header("Retry-After", fmt.Sprintf("%d", retry))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "locked", "retryAfter": retry})
		return
	}
	s.authMu.Unlock()

	if err := bcrypt.CompareHashAndPassword([]byte(entry.Hash), []byte(pin)); err != nil {
		s.authMu.Lock()
		if s.authAttempts == nil {
			s.authAttempts = map[string]*panelAuthAttempt{}
		}
		attempt = s.authAttempts[key]
		if attempt == nil {
			attempt = &panelAuthAttempt{}
			s.authAttempts[key] = attempt
		}
		attempt.Failures++
		attempt.LastSeen = now
		locked := false
		retry := 0
		attemptsLeft := 0
		if attempt.Failures >= 3 {
			durations := []time.Duration{30 * time.Second, time.Minute, 5 * time.Minute}
			index := attempt.Level
			if index >= len(durations) {
				index = len(durations) - 1
			}
			duration := durations[index]
			attempt.Level++
			attempt.Failures = 0
			attempt.LockUntil = now.Add(duration)
			locked = true
			retry = int(math.Ceil(duration.Seconds()))
		} else {
			attemptsLeft = 3 - attempt.Failures
		}
		s.authMu.Unlock()

		if locked {
			c.Header("Retry-After", fmt.Sprintf("%d", retry))
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "locked", "retryAfter": retry})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_pin", "attemptsLeft": attemptsLeft})
		return
	}

	s.authMu.Lock()
	delete(s.authAttempts, key)
	s.authMu.Unlock()
	s.setPanelAuthCookie(c, widget, entry.Version, secret)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
