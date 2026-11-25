package widget

func (s *Server) registerRoutes() {
	s.router.GET("/", s.handleLanding)
	s.router.GET("/landing/state", s.handleLandingState)
	s.router.GET("/branding/logo.png", s.handleLandingLogo)
	s.router.GET("/branding/fonts/:name", s.handleLandingFont)
	s.router.GET("/q", s.electronicQueue.GetElectronicQueue)
	s.router.GET("/s", s.scoreboard.GetScoreboard)
	s.router.GET("/b", s.bracket.GetCurrentBracket)
	s.router.GET("/b/:id", s.bracket.GetBracket)

	s.router.GET("/p/:widget", s.handlePanelPage)
	s.router.POST("/p/q/state", s.handleQueuePanelState)
	s.router.POST("/p/s/state", s.handleScoreboardPanelState)
	s.router.GET("/p/s/formats", s.handleScoreboardFormats)
	s.router.POST("/p/b/state", s.handleBracketPanelState)
	s.router.GET("/p/s/slots", s.handleScoreboardSlots)
	s.router.POST("/p/s/slot", s.handleScoreboardSlot)
	s.router.GET("/p/b/slots", s.handleBracketSlots)
	s.router.POST("/p/b/slot", s.handleBracketSlot)

	widget := s.router.Group("/widgets")
	s.bracket.RegisterRoutes(widget)
	s.scoreboard.RegisterRoutes(widget)
	s.electronicQueue.RegisterRoutes(widget)
}
