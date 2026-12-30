package main

import (
	"github.com/CalypsoSys/babalu_tfidf"
	"bufio"
	"fmt"
	"os"
)

/*
What does a high TF-IDF score mean?
The higher the TF-IDF score the more important or relevant the term is; as a term gets less relevant, its TF-IDF score will approach 0
*/
func main() {
	fmt.Println("Hello world")

	f, err := os.Open(`sample.txt`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	/*
		reader := csv.NewReader(f)
		reader.LazyQuotes = true
		reader.Read() // skip header
	*/
	reader := bufio.NewScanner(f)
	reader.Split(bufio.ScanLines)

	//bob := babalu_tfidf.Init(babalu_tfidf.AllStopWords, 2)
	bob := babalu_tfidf.Init(babalu_tfidf.NoStopWords, babalu_tfidf.AnyWords, []rune{' ', '\t', '|', '"'}, 1)
	/*
		for row, err := reader.Read(); row != nil && err == nil; row, err = reader.Read() {
			bob.AddTerms(row[0])
		}
	*/
	for reader.Scan() {
		bob.AddTerms(reader.Text())
	}

	bob.CalculateTermFrequencies()

	/*
		f.Seek(0, 0)
		reader.Read() // skip header
		for row, err := reader.Read(); row != nil && err == nil; row, err = reader.Read() {
			if bob.GetTerm(row[0]) == "" {
				fmt.Println(row[0])
			}
		}
	*/
}
