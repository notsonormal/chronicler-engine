// Package ports holds the interfaces that the application needs from the outside and
// the plain data that crosses them. It has no logic.
package ports

import "time"

// Timers do not use Clock: they use the real `time` package, which `testing/synctest` makes fake.
type Clock interface{ Now() time.Time }
