//////////////////////////////////////////////////////////////////////
//
// Your video processing service has a freemium model. Everyone has 10
// sec of free processing time on your service. After that, the
// service will kill your process, unless you are a paid premium user.
//
// Beginner Level: 10s max per request
// Advanced Level: 10s max per user (accumulated)
//

package main

import (
	"sync"
	"time"
)

// User defines the UserModel. Use this to check whether a User is a
// Premium user or not
type User struct {
	ID        int
	IsPremium bool
	TimeUsed  int64 // in seconds
}

var userRec = &UserRec{
	Rec: make(map[int]int),
}

type UserRec struct {
	Mu  sync.Mutex
	Rec map[int]int
}

// HandleRequest runs the processes requested by users. Returns false
// if process had to be killed
func HandleRequest(process func(), u *User) bool {
	if u.IsPremium {
		process()
		return true
	}

	userRec.Mu.Lock()
	exhausted := userRec.Rec[u.ID] >= 10
	userRec.Mu.Unlock()
	if exhausted {
		return false
	}

	done := make(chan struct{})
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	go func() {
		process()
		close(done)
	}()

	for {
		select {
		case <-ticker.C:
			userRec.Mu.Lock()
			if userRec.Rec[u.ID] < 10 {
				userRec.Rec[u.ID]++
			}
			exhausted := userRec.Rec[u.ID] >= 10
			userRec.Mu.Unlock()

			if exhausted {
				return false
			}

		case <-done:
			userRec.Mu.Lock()
			exhausted := userRec.Rec[u.ID] >= 10
			userRec.Mu.Unlock()
			return !exhausted
		}
	}
}

func main() {
	RunMockServer()
}
