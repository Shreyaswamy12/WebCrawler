package main

import (
	"bytes"
	"net/url"

	"golang.org/x/net/html"
)

func readAddresses(letter []byte, thisHouse string) []string {
	address := []string{}

	houseURL, err := url.Parse(thisHouse)
	if err != nil {
		return address
	}

	reader := html.NewTokenizer(bytes.NewReader(letter))

	for {
		piece := reader.Next()
		if piece == html.ErrorToken {
			break
		}
		if piece == html.StartTagToken {
			stamp := reader.Token()
			if stamp.Data == "a" {
				for _, detail := range stamp.Attr {
					if detail.Key == "href" {
						mentioned, err := url.Parse(detail.Val) //url.Parse(detail.Val) sorts the mentioned address into parts, the same way as for the house
						if err != nil {
							continue
						}
						fullAddress := houseURL.ResolveReference(mentioned) //ResolveReference completes it against the house's address
						// address = append(address, fullAddress.String())     //.String() converts it back into a string representation.
						// //
						fullAddress.Fragment = ""
						if fullAddress.Scheme == "http" || fullAddress.Scheme == "https" {
							address = append(address, fullAddress.String())
						}
					}
				}
			}
		}

	}
	return address

}
