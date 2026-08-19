package versioning

import "time"

var timeNow = func() time.Time { return time.Now().UTC() }
