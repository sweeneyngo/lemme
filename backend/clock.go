package main

import (
	"time"

	"lemme/scheduler"
)

var pstZone = time.FixedZone("PST", -8*60*60)

var dayClock = scheduler.DayClock{Loc: pstZone, Hour: 8}
