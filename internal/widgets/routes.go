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
	s.router.POST("/p/:widget/auth", s.handlePanelAuth)
	s.router.POST("/p/q/state", s.requirePanelAuth("q"), s.handleQueuePanelState)
	s.router.POST("/p/s/state", s.requirePanelAuth("s"), s.handleScoreboardPanelState)
	s.router.GET("/p/s/formats", s.requirePanelAuth("s"), s.handleScoreboardFormats)
	s.router.GET("/p/s/participants", s.requirePanelAuth("s"), s.handleScoreboardParticipants)
	s.router.POST("/p/b/state", s.requirePanelAuth("b"), s.handleBracketPanelState)
	s.router.POST("/p/b/scale", s.requirePanelAuth("b"), s.handleBracketPanelScale)
	s.router.GET("/p/s/slots", s.requirePanelAuth("s"), s.handleScoreboardSlots)
	s.router.POST("/p/s/slot", s.requirePanelAuth("s"), s.handleScoreboardSlot)
	s.router.GET("/p/b/slots", s.requirePanelAuth("b"), s.handleBracketSlots)
	s.router.POST("/p/b/slot", s.requirePanelAuth("b"), s.handleBracketSlot)

	widget := s.router.Group("/widgets")
	widget.Use(s.localWriteOnly)
	s.bracket.RegisterRoutes(widget)
	s.scoreboard.RegisterRoutes(widget)
	s.electronicQueue.RegisterRoutes(widget)
}
