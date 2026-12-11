package main

import (
	"sync"
	"time"
)

type crawlState struct {
	mutex         sync.Mutex
	addressPile   []string
	visited       map[string]bool
	inFlight      int
	housesClaimed int
	housesOK      int
	houseLimit    int
}

func newCrawlState(startingAddress string, houseLimit int) *crawlState {
	return &crawlState{
		addressPile: []string{tidyAddress(startingAddress)},
		visited:     map[string]bool{},
		houseLimit:  houseLimit,
	}
}

func (state *crawlState) takeNext() (address string, gotOne bool, finished bool) {
	state.mutex.Lock()
	defer state.mutex.Unlock()

	for len(state.addressPile) > 0 {
		next := state.addressPile[0]
		state.addressPile = state.addressPile[1:]

		if state.visited[next] {
			continue
		}
		if state.housesClaimed >= state.houseLimit {
			return "", false, true
		}

		state.visited[next] = true
		state.housesClaimed++
		state.inFlight++
		return next, true, false
	}

	if state.inFlight == 0 {
		return "", false, true
	}
	return "", false, false
}

func (state *crawlState) finishHouse(newAddresses []string, succeeded bool) {
	state.mutex.Lock()
	defer state.mutex.Unlock()

	state.inFlight--
	if succeeded {
		state.housesOK++
	}

	for _, found := range newAddresses {
		tidy := tidyAddress(found)
		if !state.visited[tidy] {
			state.addressPile = append(state.addressPile, tidy)
		}
	}
}

type shelfJob struct {
	address string
	words   []string
}

func crawl(
	startingAddress string,
	houseLimit int,
	postmen int,
	shelvers int,
	visit func(address string) (words []string, newAddresses []string, ok bool),
	shelve func(address string, words []string),
) int {
	state := newCrawlState(startingAddress, houseLimit)
	shelfQueue := make(chan shelfJob, 100)

	var postmenAtWork sync.WaitGroup
	for i := 0; i < postmen; i++ {
		postmenAtWork.Add(1)
		go func() {
			defer postmenAtWork.Done()
			for {
				address, gotOne, finished := state.takeNext()
				if finished {
					return
				}
				if !gotOne {
					time.Sleep(20 * time.Millisecond)
					continue
				}

				words, newAddresses, ok := visit(address)
				state.finishHouse(newAddresses, ok)
				if ok {
					shelfQueue <- shelfJob{address: address, words: words}
				}
			}
		}()
	}

	var shelversAtWork sync.WaitGroup
	for i := 0; i < shelvers; i++ {
		shelversAtWork.Add(1)
		go func() {
			defer shelversAtWork.Done()
			for job := range shelfQueue {
				shelve(job.address, job.words)
			}
		}()
	}

	postmenAtWork.Wait()
	close(shelfQueue)
	shelversAtWork.Wait()

	return state.housesOK
}
