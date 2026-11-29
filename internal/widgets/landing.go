package widget

import (
	"embed"
	"html/template"
	"net/http"
	"strings"

	"github.com/dreamervulpi/tourney-helper/internal/version"
	"github.com/gin-gonic/gin"
)

//go:embed assets/logo.png
var landingLogo []byte

//go:embed assets/fonts/*.woff2
var landingFonts embed.FS

var landingFontFiles = map[string]bool{
	"inter-latin-400-normal.woff2":    true,
	"inter-latin-700-normal.woff2":    true,
	"inter-latin-900-normal.woff2":    true,
	"inter-latin-900-italic.woff2":    true,
	"inter-cyrillic-400-normal.woff2": true,
	"inter-cyrillic-700-normal.woff2": true,
	"inter-cyrillic-900-normal.woff2": true,
	"inter-cyrillic-900-italic.woff2": true,
}

type landingMode struct {
	Title  string
	Href   string
	Accent string
}

type landingPageData struct {
	Lang                  string
	ActiveText            string
	InactiveText          string
	Heading               string
	Subtitle              string
	NetworkLabel          string
	BracketActive         bool
	ScoreboardActive      bool
	QueueActive           bool
	BracketTitle          string
	BracketDescription    string
	ScoreboardTitle       string
	ScoreboardDescription string
	QueueTitle            string
	QueueDescription      string
	QueueModes            []landingMode
	CreatorLabel          string
	Creator               string
	VersionLabel          string
	Version               string
}

type landingStatusResponse struct {
	Lang       string `json:"lang"`
	Bracket    bool   `json:"bracket"`
	Scoreboard bool   `json:"scoreboard"`
	Queue      bool   `json:"queue"`
}

var landingTemplate = template.Must(template.New("landing").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>TourneyHelper</title>
  <style>
    @font-face { font-family: Inter; font-style: normal; font-weight: 400; src: url('/branding/fonts/inter-latin-400-normal.woff2') format('woff2'); unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD; font-display: swap; }
    @font-face { font-family: Inter; font-style: normal; font-weight: 700; src: url('/branding/fonts/inter-latin-700-normal.woff2') format('woff2'); unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD; font-display: swap; }
    @font-face { font-family: Inter; font-style: normal; font-weight: 900; src: url('/branding/fonts/inter-latin-900-normal.woff2') format('woff2'); unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD; font-display: swap; }
    @font-face { font-family: Inter; font-style: italic; font-weight: 900; src: url('/branding/fonts/inter-latin-900-italic.woff2') format('woff2'); unicode-range: U+0000-00FF, U+0131, U+0152-0153, U+02BB-02BC, U+02C6, U+02DA, U+02DC, U+0304, U+0308, U+0329, U+2000-206F, U+20AC, U+2122, U+2190-2193, U+2212, U+2215, U+FEFF, U+FFFD; font-display: swap; }
    @font-face { font-family: Inter; font-style: normal; font-weight: 400; src: url('/branding/fonts/inter-cyrillic-400-normal.woff2') format('woff2'); unicode-range: U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116; font-display: swap; }
    @font-face { font-family: Inter; font-style: normal; font-weight: 700; src: url('/branding/fonts/inter-cyrillic-700-normal.woff2') format('woff2'); unicode-range: U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116; font-display: swap; }
    @font-face { font-family: Inter; font-style: normal; font-weight: 900; src: url('/branding/fonts/inter-cyrillic-900-normal.woff2') format('woff2'); unicode-range: U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116; font-display: swap; }
    @font-face { font-family: Inter; font-style: italic; font-weight: 900; src: url('/branding/fonts/inter-cyrillic-900-italic.woff2') format('woff2'); unicode-range: U+0301, U+0400-045F, U+0490-0491, U+04B0-04B1, U+2116; font-display: swap; }
    :root { color-scheme: dark; }
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      background: #050505;
      color: #f8fafc;
      font-family: "Inter", "Segoe UI", system-ui, sans-serif;
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 22px 32px;
    }
    .header {
      width: min(1100px, 100%);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      margin-bottom: 34px;
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .brand-logo {
      width: 40px;
      height: 40px;
      padding: 5px;
      border-radius: 12px;
      background: rgba(37, 99, 235, 0.1);
      border: 1px solid rgba(37, 99, 235, 0.22);
      box-shadow: 0 0 24px rgba(37, 99, 235, 0.16);
    }
    .brand-logo img {
      display: block;
      width: 100%;
      height: 100%;
      object-fit: contain;
    }
    .brand-name {
      font-size: 20px;
      font-weight: 900;
      font-style: italic;
      letter-spacing: -0.03em;
      text-transform: uppercase;
      white-space: nowrap;
    }
    .brand-name span { color: #2563eb; }
    .header-note {
      display: flex;
      align-items: center;
      gap: 7px;
      color: #64748b;
      font-size: 9px;
      font-weight: 900;
      font-style: italic;
      letter-spacing: 0.1em;
      text-transform: uppercase;
    }
    .header-note svg {
      width: 15px;
      height: 15px;
      flex-shrink: 0;
    }
    main {
      width: min(1100px, 100%);
    }
    .hero {
      margin-bottom: 26px;
      text-align: center;
    }
    h1 {
      margin: 0 0 10px;
      font-size: clamp(30px, 4vw, 46px);
      font-weight: 900;
      font-style: italic;
      letter-spacing: -0.04em;
      line-height: 1.03;
      text-transform: uppercase;
    }
    .hero p {
      margin: 0 auto;
      max-width: 720px;
      color: #94a3b8;
      font-size: clamp(14px, 1.5vw, 18px);
      line-height: 1.35;
    }
    .widgets {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 16px;
    }
    .widget-card {
      position: relative;
      display: block;
      min-height: 150px;
      padding: 20px 22px;
      border-radius: 22px;
      border: 1px solid rgba(255, 255, 255, 0.1);
      background: #111111;
      color: inherit;
      text-decoration: none;
      transition: transform 120ms ease, background 120ms ease, border-color 120ms ease, opacity 120ms ease;
    }
    .queue-card { grid-column: 1 / -1; }
    .widget-card.is-active:hover,
    .widget-card.is-active:focus {
      background: #151e2d;
      border-color: rgba(59, 130, 246, 0.65);
      box-shadow: 0 0 0 4px rgba(59, 130, 246, 0.14), 0 18px 60px rgba(0, 0, 0, 0.35);
      outline: none;
      transform: translateY(-3px);
    }
    .queue-card.is-active:hover,
    .queue-card.is-active:focus {
      background: #111111;
      border-color: rgba(255, 255, 255, 0.1);
      box-shadow: none;
      transform: none;
      outline: none;
    }
    .widget-card.is-inactive {
      cursor: not-allowed;
      opacity: 0.58;
    }
    .widget-card-link {
      position: absolute;
      inset: 0;
      z-index: 1;
      border-radius: inherit;
    }
    .widget-card-link:focus-visible {
      outline: 4px solid rgba(59, 130, 246, 0.35);
      outline-offset: -2px;
    }
    .widget-top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      flex-wrap: wrap;
      gap: 12px;
    }
    .card-actions {
      position: relative;
      z-index: 2;
      display: flex;
      align-items: center;
      gap: 8px;
    }
    .panel-gear {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      flex-shrink: 0;
      border-radius: 9px;
      border: 1px solid rgba(148, 163, 184, 0.18);
      background: rgba(148, 163, 184, 0.07);
      color: #cbd5e1;
      transition: background 120ms ease, border-color 120ms ease, color 120ms ease;
    }
    .panel-gear:hover,
    .panel-gear:focus-visible {
      color: #fff;
      background: rgba(59, 130, 246, 0.18);
      border-color: rgba(59, 130, 246, 0.45);
      outline: none;
    }
    .panel-gear svg { width: 17px; height: 17px; }
    .is-inactive .panel-gear {
      opacity: 0.4;
      pointer-events: none;
    }
    .widget-heading {
      display: flex;
      align-items: center;
      gap: 12px;
      min-width: 0;
      flex: 1;
    }
    .widget-icon {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 46px;
      height: 46px;
      border-radius: 14px;
      border: 1px solid rgba(255, 255, 255, 0.1);
      background: rgba(255, 255, 255, 0.04);
    }
    .widget-icon svg { width: 23px; height: 23px; }
    .icon-bracket { color: #a855f7; background: rgba(168, 85, 247, 0.1); border-color: rgba(168, 85, 247, 0.22); }
    .icon-scoreboard { color: #22c55e; background: rgba(34, 197, 94, 0.1); border-color: rgba(34, 197, 94, 0.22); }
    .icon-queue { color: #3b82f6; background: rgba(59, 130, 246, 0.1); border-color: rgba(59, 130, 246, 0.22); }
    .status {
      padding: 7px 12px;
      border-radius: 999px;
      border: 1px solid rgba(148, 163, 184, 0.16);
      color: #94a3b8;
      background: rgba(148, 163, 184, 0.07);
      font-size: 11px;
      font-weight: 900;
      font-style: italic;
      letter-spacing: 0.12em;
      text-transform: uppercase;
      white-space: nowrap;
    }
    .is-active .status {
      color: #86efac;
      background: rgba(34, 197, 94, 0.1);
      border-color: rgba(34, 197, 94, 0.28);
    }
    .widget-card h2 {
      margin: 0;
      min-width: 0;
      font-size: clamp(20px, 2.4vw, 28px);
      font-weight: 900;
      font-style: italic;
      letter-spacing: -0.03em;
      text-transform: uppercase;
    }
    .widget-card p {
      margin: 13px 0 0;
      color: #94a3b8;
      font-size: 14px;
      line-height: 1.35;
    }
    .mode-grid {
      display: grid;
      grid-template-columns: repeat(5, minmax(0, 1fr));
      gap: 8px;
      margin-top: 16px;
    }
    .mode {
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 7px;
      min-width: 0;
      padding: 9px 7px;
      border-radius: 12px;
      border: 1px solid rgba(255, 255, 255, 0.1);
      background: rgba(255, 255, 255, 0.035);
      color: #cbd5e1;
      font-size: 10px;
      font-weight: 900;
      font-style: italic;
      letter-spacing: 0.04em;
      text-transform: uppercase;
      text-decoration: none;
      transition: background 120ms ease, border-color 120ms ease, color 120ms ease, transform 120ms ease, box-shadow 120ms ease;
    }
    .is-active .mode:hover,
    .is-active .mode:focus {
      color: #ffffff;
      background: rgba(59, 130, 246, 0.15);
      border-color: rgba(59, 130, 246, 0.5);
      box-shadow: 0 10px 24px rgba(0, 0, 0, 0.3);
      outline: none;
      transform: translateY(-2px);
    }
    .is-inactive .mode {
      pointer-events: none;
      opacity: 0.55;
    }
    .mode-dot {
      width: 8px;
      height: 8px;
      flex-shrink: 0;
      border-radius: 999px;
      background: var(--accent);
      box-shadow: 0 0 10px var(--accent);
    }
    .footer {
      width: min(1100px, 100%);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      margin-top: 30px;
      padding-top: 14px;
      border-top: 1px solid rgba(255, 255, 255, 0.08);
      color: #64748b;
      font-size: 10px;
      font-weight: 900;
      font-style: italic;
      letter-spacing: 0.12em;
      text-transform: uppercase;
    }
    .footer strong {
      color: #cbd5e1;
      font-weight: 900;
    }
    @media (max-width: 860px) {
      .header { margin-bottom: 28px; }
      .widgets { grid-template-columns: 1fr; }
      .queue-card { grid-column: auto; }
      .mode-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    }
    @media (max-width: 520px) {
      body { padding: 16px; }
      .header {
        margin-bottom: 20px;
        flex-wrap: wrap;
        gap: 10px;
      }
      .brand-name { font-size: 16px; }
      .header-note {
        margin-left: auto;
        gap: 5px;
        font-size: clamp(7px, 2.2vw, 9px);
        white-space: nowrap;
      }
      .header-note svg {
        width: 12px;
        height: 12px;
      }
      .widgets { gap: 10px; }
      .widget-card {
        min-height: 0;
        padding: 14px;
        border-radius: 16px;
      }
      .widget-card p { display: none; }
      .mode-grid { display: none; }
      .widget-top {
        flex-direction: column;
        align-items: stretch;
        gap: 8px;
      }
      .widget-heading { gap: 9px; }
      .widget-icon {
        width: 36px;
        height: 36px;
        border-radius: 11px;
      }
      .widget-icon svg { width: 19px; height: 19px; }
      .widget-card h2 { font-size: 16px; }
      .card-actions {
        width: 100%;
        justify-content: space-between;
      }
      .status {
        padding: 5px 9px;
        font-size: 9px;
        letter-spacing: 0.08em;
      }
      .panel-gear {
        width: 30px;
        height: 30px;
      }
      .panel-gear svg { width: 15px; height: 15px; }
    }
  </style>
</head>
<body data-active-text="{{.ActiveText}}" data-inactive-text="{{.InactiveText}}">
  <header class="header">
    <div class="brand">
      <div class="brand-logo">
        <img src="/branding/logo.png" alt="TourneyHelper">
      </div>
      <div class="brand-name">TOURNEY<span>HELPER</span></div>
    </div>
    <div class="header-note">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="16" y="16" width="6" height="6" rx="1"/><rect x="2" y="16" width="6" height="6" rx="1"/><rect x="9" y="2" width="6" height="6" rx="1"/><path d="M5 16v-3a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v3"/><path d="M12 12V8"/></svg>
      {{.NetworkLabel}}
    </div>
  </header>

  <main>
    <section class="hero">
      <h1>{{.Heading}}</h1>
      <p>{{.Subtitle}}</p>
    </section>

    <section class="widgets">
      <div class="widget-card {{if .BracketActive}}is-active{{else}}is-inactive{{end}}"
           data-widget="bracket"
           data-active="{{.BracketActive}}">
        <a class="widget-card-link"
           data-link
           data-href="/b"
           {{if .BracketActive}}href="/b"{{end}}
           aria-label="{{.BracketTitle}}"></a>
        <div class="widget-top">
          <div class="widget-heading">
            <span class="widget-icon icon-bracket">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><circle cx="18" cy="6" r="3"/><path d="M18 9v2c0 .6-.4 1-1 1H7c-.6 0-1-.4-1-1V9"/><path d="M12 12v3"/></svg>
            </span>
            <h2>{{.BracketTitle}}</h2>
          </div>
          <div class="card-actions">
            <span class="status" data-status>{{if .BracketActive}}{{.ActiveText}}{{else}}{{.InactiveText}}{{end}}</span>
            <a class="panel-gear"
               data-panel-link
               data-href="/p/b"
               {{if .BracketActive}}href="/p/b"{{end}}
               aria-label="Settings">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/><circle cx="12" cy="12" r="3"/></svg>
            </a>
          </div>
        </div>
        <p>{{.BracketDescription}}</p>
      </div>

      <div class="widget-card {{if .ScoreboardActive}}is-active{{else}}is-inactive{{end}}"
           data-widget="scoreboard"
           data-active="{{.ScoreboardActive}}">
        <a class="widget-card-link"
           data-link
           data-href="/s"
           {{if .ScoreboardActive}}href="/s"{{end}}
           aria-label="{{.ScoreboardTitle}}"></a>
        <div class="widget-top">
          <div class="widget-heading">
            <span class="widget-icon icon-scoreboard">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="14.5 17.5 3 6 3 3 6 3 17.5 14.5"/><line x1="13" x2="19" y1="19" y2="13"/><line x1="16" x2="20" y1="16" y2="20"/><line x1="19" x2="21" y1="21" y2="19"/><polyline points="14.5 6.5 18 3 21 3 21 6 17.5 9.5"/><line x1="5" x2="9" y1="14" y2="18"/><line x1="7" x2="4" y1="17" y2="20"/><line x1="3" x2="5" y1="19" y2="21"/></svg>
            </span>
            <h2>{{.ScoreboardTitle}}</h2>
          </div>
          <div class="card-actions">
            <span class="status" data-status>{{if .ScoreboardActive}}{{.ActiveText}}{{else}}{{.InactiveText}}{{end}}</span>
            <a class="panel-gear"
               data-panel-link
               data-href="/p/s"
               {{if .ScoreboardActive}}href="/p/s"{{end}}
               aria-label="Settings">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/><circle cx="12" cy="12" r="3"/></svg>
            </a>
          </div>
        </div>
        <p>{{.ScoreboardDescription}}</p>
      </div>

      <div class="widget-card queue-card {{if .QueueActive}}is-active{{else}}is-inactive{{end}}"
           data-widget="queue"
           data-active="{{.QueueActive}}">
        <div class="widget-top">
          <div class="widget-heading">
            <span class="widget-icon icon-queue">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 5h10"/><path d="M11 12h10"/><path d="M11 19h10"/><path d="M4 4h1v5"/><path d="M4 9h2"/><path d="M6.5 20H3.4c0-1 2.6-1.925 2.6-3.5a1.5 1.5 0 0 0-2.6-1.02"/></svg>
            </span>
            <h2>{{.QueueTitle}}</h2>
          </div>
          <div class="card-actions">
            <span class="status" data-status>{{if .QueueActive}}{{.ActiveText}}{{else}}{{.InactiveText}}{{end}}</span>
            <a class="panel-gear"
               data-panel-link
               data-href="/p/q"
               {{if .QueueActive}}href="/p/q"{{end}}
               aria-label="Settings">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/><circle cx="12" cy="12" r="3"/></svg>
            </a>
          </div>
        </div>
        <p>{{.QueueDescription}}</p>

        <div class="mode-grid">
          {{range .QueueModes}}
          <a class="mode"
             data-link
             data-href="{{.Href}}"
             {{if $.QueueActive}}href="{{.Href}}"{{end}}
             style="--accent: {{.Accent}}">
            <span class="mode-dot"></span>
            <span>{{.Title}}</span>
          </a>
          {{end}}
        </div>
      </div>
    </section>
  </main>

  <footer class="footer">
    <span>{{.CreatorLabel}}: <strong>{{.Creator}}</strong></span>
    <span>{{.VersionLabel}}: <strong>{{.Version}}</strong></span>
  </footer>

  <script>
    (function () {
      const activeText = document.body.dataset.activeText || 'Running';
      const inactiveText = document.body.dataset.inactiveText || 'Not running';
      let lastSignature = '';
      let failures = 0;

      function applyStatus(status) {
        document.querySelectorAll('[data-widget]').forEach((card) => {
          const active = Boolean(status[card.dataset.widget]);

          card.dataset.active = String(active);
          card.classList.toggle('is-active', active);
          card.classList.toggle('is-inactive', !active);

          const statusEl = card.querySelector('[data-status]');
          if (statusEl) statusEl.textContent = active ? activeText : inactiveText;

          card.querySelectorAll('[data-link]').forEach((link) => {
            if (active) {
              link.setAttribute('href', link.dataset.href || '');
              link.tabIndex = 0;
            } else {
              link.removeAttribute('href');
              link.tabIndex = -1;
            }
          });

          card.querySelectorAll('[data-panel-link]').forEach((link) => {
            if (active) {
              link.setAttribute('href', link.dataset.href || '');
              link.tabIndex = 0;
            } else {
              link.removeAttribute('href');
              link.tabIndex = -1;
            }
          });
        });
      }

      async function refresh() {
        try {
          const response = await fetch('/landing/state', { cache: 'no-store' });
          if (!response.ok) return;

          const status = await response.json();
          if (status.lang && status.lang !== document.documentElement.lang) {
            window.location.reload();
            return;
          }

          const signature = JSON.stringify(status);
          failures = 0;

          if (signature === lastSignature) return;
          lastSignature = signature;
          applyStatus(status);
        } catch (err) {
          failures += 1;
          if (failures >= 3) {
            const empty = { bracket: false, scoreboard: false, queue: false };
            applyStatus(empty);
            lastSignature = JSON.stringify(empty);
          }
        }
      }

      refresh();
      setInterval(refresh, 1000);
    })();
  </script>
</body>
</html>`))

func (s *Server) handleLanding(c *gin.Context) {
	lang := s.landingLanguage(c)
	data := buildLandingPageData(s, lang)

	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := landingTemplate.Execute(c.Writer, data); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}
}

func (s *Server) handleLandingState(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, landingStatusResponse{
		Lang:       s.landingLanguage(c),
		Bracket:    s.bracket.Available(),
		Scoreboard: s.scoreboard.Available(),
		Queue:      s.electronicQueue.Available(),
	})
}

func (s *Server) handleLandingLogo(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, "image/png", landingLogo)
}

func (s *Server) handleLandingFont(c *gin.Context) {
	name := c.Param("name")
	if !landingFontFiles[name] {
		c.Status(http.StatusNotFound)
		return
	}

	data, err := landingFonts.ReadFile("assets/fonts/" + name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Data(http.StatusOK, "font/woff2", data)
}

func buildLandingPageData(s *Server, lang string) landingPageData {
	activeText := "Работает"
	inactiveText := "Не запущен"
	heading := "Выберите виджет"
	subtitle := "Запущенные виджеты становятся доступны для открытия на этом устройстве."
	networkLabel := "Локальная сеть"
	creatorLabel := "Создатель"
	versionLabel := "Версия"
	bracketTitle := "Турнирная сетка"
	bracketDescription := "Текущая турнирная сетка турнира."
	scoreboardTitle := "Счёт матча"
	scoreboardDescription := "Счёт и данные игроков."
	queueTitle := "Виджет очереди"
	queueDescription := "Разные режимы одного виджета: онлайн, оффлайн, дуэли, лобби и испытание."
	modes := []landingMode{
		{Title: "Онлайн", Href: "/q?mode=online", Accent: "#3b82f6"},
		{Title: "Оффлайн", Href: "/q?mode=offline", Accent: "#10b981"},
		{Title: "Дуэли", Href: "/q?mode=lobby", Accent: "#f59e0b"},
		{Title: "Лобби", Href: "/q?mode=matchmaking", Accent: "#d946ef"},
		{Title: "Испытание", Href: "/q?mode=trial&view=trial-participants", Accent: "#f43f5e"},
	}

	if lang == "en" {
		activeText = "Running"
		inactiveText = "Not running"
		heading = "Choose a widget"
		subtitle = "Running widgets become available to open on this device."
		networkLabel = "Local network"
		creatorLabel = "Creator"
		versionLabel = "Version"
		bracketTitle = "Tournament bracket"
		bracketDescription = "Current tournament bracket."
		scoreboardTitle = "Match scoreboard"
		scoreboardDescription = "Match score and player data."
		queueTitle = "Electronic queue widget"
		queueDescription = "Different modes of one widget: online, offline, duels, lobby and trial."
		modes = []landingMode{
			{Title: "Online", Href: "/q?mode=online", Accent: "#3b82f6"},
			{Title: "Offline", Href: "/q?mode=offline", Accent: "#10b981"},
			{Title: "Duels", Href: "/q?mode=lobby", Accent: "#f59e0b"},
			{Title: "Lobby", Href: "/q?mode=matchmaking", Accent: "#d946ef"},
			{Title: "Trial", Href: "/q?mode=trial&view=trial-participants", Accent: "#f43f5e"},
		}
	}

	return landingPageData{
		Lang:                  lang,
		ActiveText:            activeText,
		InactiveText:          inactiveText,
		Heading:               heading,
		Subtitle:              subtitle,
		NetworkLabel:          networkLabel,
		BracketActive:         s.bracket.Available(),
		ScoreboardActive:      s.scoreboard.Available(),
		QueueActive:           s.electronicQueue.Available(),
		BracketTitle:          bracketTitle,
		BracketDescription:    bracketDescription,
		ScoreboardTitle:       scoreboardTitle,
		ScoreboardDescription: scoreboardDescription,
		QueueTitle:            queueTitle,
		QueueDescription:      queueDescription,
		QueueModes:            modes,
		CreatorLabel:          creatorLabel,
		Creator:               "DreamerVulpi",
		VersionLabel:          versionLabel,
		Version:               version.Current,
	}
}

func (s *Server) landingLanguage(c *gin.Context) string {
	if value := s.Language(); value != "" {
		return value
	}
	if value := strings.ToLower(strings.TrimSpace(c.Query("lang"))); value == "ru" || value == "en" {
		return value
	}
	return landingLanguage(c.GetHeader("Accept-Language"))
}

func landingLanguage(acceptLanguage string) string {
	if strings.Contains(strings.ToLower(acceptLanguage), "ru") {
		return "ru"
	}
	return "en"
}
