package derive

import "sync/atomic"

var l2Target atomic.Uint64

// SetStopTargets is called once at startup from main.go
func SetStopTargets(l2 uint64) {
	l2Target.Store(l2)
}

func reachedL2(n uint64) bool { t := l2Target.Load(); return t > 0 && n >= t }
