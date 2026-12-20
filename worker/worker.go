package worker

import (
	"log"
	"time"

	"github.com/maussym/Assignment_2_MaussymzhanMakazhan/model"
)

func Run(stop <-chan struct{}, stats func() model.Stats) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			current := stats()
			log.Printf("requests=%d keys=%d", current.Requests, current.Keys)
		case <-stop:
			return
		}
	}
}
