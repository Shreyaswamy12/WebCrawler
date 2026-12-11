Go Web Crawler with a MongoDB Inverted Index

A small concurrent web crawler written in Go. It visits pages breadth-first, extracts words and links, stores a word-to-pages inverted index in MongoDB, and lets you look up which crawled pages contain a word.

This is a learning project, written step by step while studying Go. It is not production software. Built with assistance.

Author: Shreya


What it does

1.Starts from one address and keeps a queue of addresses to visit.
2.Fetches each page over HTTP and parses the HTML.
3.Reads the first 500 words of each page's text and collects every <a href> link.
4.Adds new links to the queue, skipping pages already visited.
5.Writes word -> list of pages into MongoDB.
6.Answers searches such as "which crawled pages contain books?" with a single database lookup.


REQUIREMENTS

->Go : The MongoDB driver v2 needs a recent Go toolchain, so check its go.mod if the build fails.
->A MongoDB server reachable at mongodb://localhost:27017. 
->Internet access to the site you crawl.

OUTPUT

PS C:\Users\Shreya\Desktop\WebCrawler> go run . -mode benchmark -limit 20
visited https://books.toscrape.com/ - 303 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books_1/ - 300 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books/travel_2/ - 217 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/mystery_3/ - 309 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/historical-fiction_4/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/sequential-art_5/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/classics_6/ - 278 words, 92 addresses found
visited https://books.toscrape.com/catalogue/category/books/philosophy_7/ - 209 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/romance_8/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/womens-fiction_9/ - 269 words, 88 addresses found
visited https://books.toscrape.com/catalogue/category/books/fiction_10/ - 303 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/childrens_11/ - 301 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/religion_12/ - 176 words, 68 addresses found
visited https://books.toscrape.com/catalogue/category/books/nonfiction_13/ - 316 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/music_14/ - 232 words, 80 addresses found
visited https://books.toscrape.com/catalogue/category/books/default_15/ - 306 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/science-fiction_16/ - 258 words, 86 addresses found
visited https://books.toscrape.com/catalogue/category/books/sports-and-games_17/ - 163 words, 64 addresses found
visited https://books.toscrape.com/catalogue/category/books/add-a-comment_18/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/fantasy_19/ - 310 words, 95 addresses found
RESULT: 1 postmen, 20 houses, took 8.3519501s
visited https://books.toscrape.com/ - 303 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books_1/ - 300 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books/travel_2/ - 217 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/mystery_3/ - 309 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/historical-fiction_4/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/sequential-art_5/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/classics_6/ - 278 words, 92 addresses found
visited https://books.toscrape.com/catalogue/category/books/philosophy_7/ - 209 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/romance_8/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/womens-fiction_9/ - 269 words, 88 addresses found
visited https://books.toscrape.com/catalogue/category/books/fiction_10/ - 303 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/childrens_11/ - 301 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/religion_12/ - 176 words, 68 addresses found
visited https://books.toscrape.com/catalogue/category/books/nonfiction_13/ - 316 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/music_14/ - 232 words, 80 addresses found
visited https://books.toscrape.com/catalogue/category/books/default_15/ - 306 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/science-fiction_16/ - 258 words, 86 addresses found
visited https://books.toscrape.com/catalogue/category/books/sports-and-games_17/ - 163 words, 64 addresses found
visited https://books.toscrape.com/catalogue/category/books/add-a-comment_18/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/fantasy_19/ - 310 words, 95 addresses found
RESULT: 2 postmen, 20 houses, took 4.1285781s
visited https://books.toscrape.com/ - 303 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books_1/ - 300 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books/mystery_3/ - 309 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/historical-fiction_4/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/sequential-art_5/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/travel_2/ - 217 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/classics_6/ - 278 words, 92 addresses found
visited https://books.toscrape.com/catalogue/category/books/philosophy_7/ - 209 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/romance_8/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/womens-fiction_9/ - 269 words, 88 addresses found
visited https://books.toscrape.com/catalogue/category/books/fiction_10/ - 303 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/religion_12/ - 176 words, 68 addresses found
visited https://books.toscrape.com/catalogue/category/books/childrens_11/ - 301 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/nonfiction_13/ - 316 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/music_14/ - 232 words, 80 addresses found
visited https://books.toscrape.com/catalogue/category/books/default_15/ - 306 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/science-fiction_16/ - 258 words, 86 addresses found
visited https://books.toscrape.com/catalogue/category/books/sports-and-games_17/ - 163 words, 64 addresses found
visited https://books.toscrape.com/catalogue/category/books/add-a-comment_18/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/fantasy_19/ - 310 words, 95 addresses found
RESULT: 4 postmen, 20 houses, took 5.5478924s
PS C:\Users\Shreya\Desktop\WebCrawler> go run . -mode search -word books 
books appears in 20 houses:
   https://books.toscrape.com/
   https://books.toscrape.com/catalogue/category/books_1/
   https://books.toscrape.com/catalogue/category/books/mystery_3/
   https://books.toscrape.com/catalogue/category/books/historical-fiction_4/
   https://books.toscrape.com/catalogue/category/books/sequential-art_5/
   https://books.toscrape.com/catalogue/category/books/travel_2/
   https://books.toscrape.com/catalogue/category/books/classics_6/
   https://books.toscrape.com/catalogue/category/books/philosophy_7/
   https://books.toscrape.com/catalogue/category/books/romance_8/
   https://books.toscrape.com/catalogue/category/books/womens-fiction_9/
   https://books.toscrape.com/catalogue/category/books/fiction_10/
   https://books.toscrape.com/catalogue/category/books/religion_12/
   https://books.toscrape.com/catalogue/category/books/childrens_11/
   https://books.toscrape.com/catalogue/category/books/nonfiction_13/
   https://books.toscrape.com/catalogue/category/books/music_14/
   https://books.toscrape.com/catalogue/category/books/default_15/
   https://books.toscrape.com/catalogue/category/books/science-fiction_16/
   https://books.toscrape.com/catalogue/category/books/sports-and-games_17/
   https://books.toscrape.com/catalogue/category/books/add-a-comment_18/
   https://books.toscrape.com/catalogue/category/books/fantasy_19/
PS C:\Users\Shreya\Desktop\WebCrawler> go run . -mode crawl -limit 20 -postmen 4
visited https://books.toscrape.com/ - 303 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books_1/ - 300 words, 94 addresses found
visited https://books.toscrape.com/catalogue/category/books/historical-fiction_4/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/travel_2/ - 217 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/mystery_3/ - 309 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/sequential-art_5/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/classics_6/ - 278 words, 92 addresses found
visited https://books.toscrape.com/catalogue/category/books/romance_8/ - 312 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/philosophy_7/ - 209 words, 76 addresses found
visited https://books.toscrape.com/catalogue/category/books/womens-fiction_9/ - 269 words, 88 addresses found
visited https://books.toscrape.com/catalogue/category/books/fiction_10/ - 303 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/religion_12/ - 176 words, 68 addresses found
visited https://books.toscrape.com/catalogue/category/books/childrens_11/ - 301 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/nonfiction_13/ - 316 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/music_14/ - 232 words, 80 addresses found
visited https://books.toscrape.com/catalogue/category/books/default_15/ - 306 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/sports-and-games_17/ - 163 words, 64 addresses found
visited https://books.toscrape.com/catalogue/category/books/science-fiction_16/ - 258 words, 86 addresses found
visited https://books.toscrape.com/catalogue/category/books/add-a-comment_18/ - 311 words, 95 addresses found
visited https://books.toscrape.com/catalogue/category/books/fantasy_19/ - 310 words, 95 addresses found
crawled 20 houses with 4 postmen in 5.2956292s
PS C:\Users\Shreya\Desktop\WebCrawler> 




Outside the Go standard library it uses two packages:

->golang.org/x/net/html for HTML tokenizing
->go.mongodb.org/mongo-driver/v2 for MongoDB
So this is not a standard-library-only project.

Tested on Windows (PowerShell) with a local MongoDB. Not tested on macOS or Linux.

USAGE

go run . -mode crawl -limit 20 -postmen 4
go run . -mode search -word books
go run . -mode benchmark -limit 20

Flag	    Default	                            Meaning
-mode	    crawl	                            crawl, search or benchmark
-start	    https://books.toscrape.com/	        First address to visit
-limit	    20	                                Maximum number of pages to attempt
-postmen	4	                                Number of concurrent fetch workers
-shelvers	2	                                Number of concurrent database-writer workers
-word	    empty	                            Word to look up (search mode)
-cabinet	mongodb://localhost:27017	        MongoDB address

Benchmark mode deletes the directory collection in the webcrawler database before each timed run, then crawls with 1, 2 and 4 workers.

Only crawl sites you are allowed to crawl. The default, books.toscrape.com, is a practice site built for this purpose.

HOW IT WORKS

main.go
  |
  v
crawl()  -- shared state: address queue, visited set, counters (guarded by a mutex)
  |
  |-- N fetch workers ("postmen"):  take address -> fetch -> parse -> send result to channel
  |
  |-- channel (buffered, 100)
  |
  '-- M index writers ("shelvers"): receive result -> upsert words into MongoDB

  Queue and BFS. Addresses are taken from the front of a slice and new ones are appended to the back (first in, first out), so pages closer to the start are visited first. With several workers, pages are started in queue order but can finish out of order, so the visiting order is approximately breadth-first, not strictly.

Visited set and address normalization. A map records pages already handed to a worker. Addresses are normalized before comparison: lowercase host, #fragment removed, empty path becomes /, and a trailing /index.html is treated as the folder itself. The index.html rule is a heuristic and will be wrong for some sites.

Parsing. Text outside <script> and <style> is split on whitespace. Punctuation is trimmed from both ends of each word, and words are lowercased. Only the first 500 words per page are kept. Links are taken from <a href>, resolved against the current page's address, and kept only if they are http or https.

Inverted index. One MongoDB document per word:
{ "_id": "books", "houses": ["https://books.toscrape.com/", "https://books.toscrape.com/catalogue/category/books_1/"] }

Each word is written with an upsert and $addToSet, so a page is listed at most once per word. Search looks the word up by _id.

Concurrency. Fetching and parsing (stage 1) and database writing (stage 2) run as separate goroutine pools connected by a buffered channel. Shared crawl state is protected by one sync.Mutex, which is held only for short bookkeeping, never during a network request. A worker that finds the queue temporarily empty while others are still working sleeps 20 ms and asks again.

Timing. time.Now() and time.Since() around each crawl.

FILES

File	        Purpose
main.go	        Flags, mode selection, timing
crawl.go	    Shared state, worker pools, channel
fetch.go	    HTTP fetch with a 15-second timeout
parse.go	    Extract the first 500 words
addresses.go	Extract and resolve links
tidy.go	        Address normalization
directory.go	MongoDB connect, write, search, empty

How much to trust these:

Each number is a single run on one machine and one home network. There is no repeated-trial statistics.
The 1-worker run went first, so it may include one-time costs (DNS lookup, connection setup, server caching). 2 workers being more than 2x faster is a sign of that noise.
A separate normal crawl with 4 workers took 4.21 s, against 1.53 s in the benchmark, so run-to-run variation here was about 2.7x.
The safe conclusion is that several workers were clearly faster than one on this site. The exact speedup is not established.

Search check: after crawling 20 pages, searching books returned 20 pages.

On the pages crawled in this test, none had more than 500 words (the largest had 316), so the 500-word limit did not change what was indexed there.