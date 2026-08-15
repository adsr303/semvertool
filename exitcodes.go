package main

// Exit status codes used by semvertool
const (
	ExitOK            = 0 // success / true
	ExitFalse         = 1 // comparison false / validation failed
	ExitBadArgs       = 2 // bad arguments
	ExitInvalidSemver = 3 // invalid semver input
)
