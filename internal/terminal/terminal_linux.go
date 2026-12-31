package terminal

import "syscall"

const (
	getTermios = syscall.TCGETS
	setTermios = syscall.TCSETS + 2 // TCSETSF: also drop unread input
)
