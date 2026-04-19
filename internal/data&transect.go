package internal

import (
	"math/rand"
	"time"
)

func Data() string {
	return time.Now().Format("02.01.2006 15:04")
}

func Transaction() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(900000000) + 100000000
}
