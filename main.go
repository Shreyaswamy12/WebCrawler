package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func visitHouse(address string) ([]string, []string, bool) {
	letter, err := sendPostman(address)
	if err != nil {
		fmt.Println("could not reach", address, ":", err)
		return nil, nil, false
	}

	words := readWords(letter, 500)
	newAddresses := readAddresses(letter, address)
	fmt.Println("visited", address, "-", len(words), "words,", len(newAddresses), "addresses found")
	return words, newAddresses, true
}

func timedCrawl(cabinet *mongo.Client, startingAddress string, houseLimit, postmen, shelvers int) (int, time.Duration) {
	shelve := func(address string, words []string) {
		err := recordWords(cabinet, address, words)
		if err != nil {
			fmt.Println("could not shelve the words for", address, ":", err)
		}
	}

	began := time.Now()
	housesOK := crawl(startingAddress, houseLimit, postmen, shelvers, visitHouse, shelve)
	return housesOK, time.Since(began)
}

func main() {
	mode := flag.String("mode", "crawl", "what to do: crawl, search or benchmark")
	startingAddress := flag.String("start", "https://books.toscrape.com/", "the first address to visit")
	houseLimit := flag.Int("limit", 20, "the most houses to visit")
	postmen := flag.Int("postmen", 4, "how many postmen work at the same time")
	shelvers := flag.Int("shelvers", 2, "how many shelvers write to the database at the same time")
	word := flag.String("word", "", "the word to look up (search mode)")
	cabinetAddress := flag.String("cabinet", "mongodb://localhost:27017", "where MongoDB is running")
	flag.Parse()

	cabinet, err := openCabinet(*cabinetAddress)
	if err != nil {
		fmt.Println("could not open the filing cabinet:", err)
		return
	}
	defer cabinet.Disconnect(context.TODO())

	switch *mode {
	case "crawl":
		housesOK, took := timedCrawl(cabinet, *startingAddress, *houseLimit, *postmen, *shelvers)
		fmt.Println("crawled", housesOK, "houses with", *postmen, "postmen in", took)

	case "search":
		if *word == "" {
			fmt.Println("give a word to look up, for example: go run . -mode search -word books")
			return
		}
		houses, err := searchDirectory(cabinet, *word)
		if err != nil {
			fmt.Println("could not search the directory book:", err)
			return
		}
		if len(houses) == 0 {
			fmt.Println("no house mentions", *word)
			return
		}
		fmt.Println(*word, "appears in", len(houses), "houses:")
		for i, house := range houses {
			if i == 20 {
				fmt.Println("  ...and", len(houses)-20, "more")
				break
			}
			fmt.Println("  ", house)
		}

	case "benchmark":
		for _, howMany := range []int{1, 2, 4} {
			err := emptyDirectoryBook(cabinet)
			if err != nil {
				fmt.Println("could not empty the directory book:", err)
				return
			}
			housesOK, took := timedCrawl(cabinet, *startingAddress, *houseLimit, howMany, *shelvers)
			fmt.Println("RESULT:", howMany, "postmen,", housesOK, "houses, took", took)
		}

	default:
		fmt.Println("unknown mode:", *mode, "- use crawl, search or benchmark")
	}
}
