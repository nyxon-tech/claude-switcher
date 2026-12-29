package platform

// Look is how the person set up their screen, for the window to follow.
type Look struct {
	Dark  bool // dark windows
	Still bool // less motion
	Solid bool // less transparency
}
