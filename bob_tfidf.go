package babalu_tfidf

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

type BobTFIDF interface {
	AddTerms(data string)
	CalculateTermFrequencies()
	GetTerm(data string) string
}

type termWeight struct {
	name        string
	count       int
	totalWeight float64
}

type bobTFIDF struct {
	wordTypes       int
	wordSeps        map[rune]bool
	minWordLen      int
	stopWords       map[string]bool
	allDocTermCount map[string]int
	termIndex       int
	docTermCount    map[int]int
	termsCount      map[int]map[string]int
	weights         map[string]*termWeight
	keys            []string
}

const (
	defaultMaxTermSize = 25

	NoStopWords       = 0x0000
	StandardStopWords = 0x0001
	LongListStopWords = 0x0002
	GoogleStopWords   = 0x0004
	MySqlStopWords    = 0x0008

	AnyWords     = 0x0000
	AlphaWords   = 0x0001
	NumericWords = 0x0002
)

var (
	AllStopWords = StandardStopWords | LongListStopWords | GoogleStopWords | MySqlStopWords
)

func Init(stopWords int, wordTypes int, wordSeps []rune, minWordLen int) BobTFIDF {
	bob := bobTFIDF{
		wordTypes:       wordTypes,
		minWordLen:      minWordLen,
		stopWords:       map[string]bool{},
		allDocTermCount: map[string]int{},
		docTermCount:    map[int]int{},
		termsCount:      map[int]map[string]int{},
		weights:         map[string]*termWeight{},
		keys:            []string{},
	}

	if wordSeps == nil {
		wordSeps = []rune{' ', '\t'}
	}
	bob.wordSeps = map[rune]bool{}
	for _, c := range wordSeps {
		bob.wordSeps[c] = true
	}

	bob.initStopWords(stopWords)

	return &bob
}

func (bob *bobTFIDF) isStopWord(term string) bool {
	if _, ok := bob.stopWords[term]; ok {
		return true
	}

	return false
}

func (bob *bobTFIDF) initStopWords(stopWords int) {
	if (stopWords & StandardStopWords) != 0 {
		bob.addMap(defaultStopWords)
	}
	if (stopWords & LongListStopWords) != 0 {
		bob.addMap(longStopWords)
	}
	if (stopWords & GoogleStopWords) != 0 {
		bob.addMap(googsStopWords)
	}
	if (stopWords & MySqlStopWords) != 0 {
		bob.addMap(mysqlStopWords)
	}
}

func (bob *bobTFIDF) addMap(union map[string]bool) {
	for k, v := range union {
		bob.stopWords[k] = v
	}
}

func (bob *bobTFIDF) AddTerms(data string) {
	allTerms := bob.splitTerms(data)

	termCounts := map[string]int{}
	allDocTermSet := map[string]bool{}
	added := 0
	for _, term := range allTerms {
		if len(term) >= bob.minWordLen && !bob.isStopWord(term) {
			added++

			if _, ok := allDocTermSet[term]; !ok {
				if count, ok := bob.allDocTermCount[term]; ok {
					bob.allDocTermCount[term] = count + 1
				} else {
					bob.allDocTermCount[term] = 1
				}
				allDocTermSet[term] = true
			}

			if count, ok := termCounts[term]; ok {
				termCounts[term] = count + 1
			} else {
				termCounts[term] = 1
			}
		}
	}

	if added > 0 {
		bob.termsCount[bob.termIndex] = termCounts
		bob.docTermCount[bob.termIndex] = added
	}
	bob.termIndex++
}

func (bob *bobTFIDF) CalculateTermFrequencies() {
	for row, totalTermsInDoc := range bob.docTermCount {
		for key, value := range bob.termsCount[row] {
			tf := float64(value) / float64(totalTermsInDoc)
			idf := math.Log(float64(bob.termIndex) / float64(bob.allDocTermCount[key]))
			weight := tf * idf

			if weight != math.Inf(1) && weight != math.Inf(-1) && !math.IsNaN(weight) {
				if curWeight, ok := bob.weights[key]; ok {
					curWeight.count++
					curWeight.totalWeight += weight
				} else {
					bob.weights[key] = &termWeight{name: key, count: 1, totalWeight: weight}
				}
			}
		}
	}

	bob.keys = make([]string, 0, len(bob.weights))

	for key := range bob.weights {
		bob.keys = append(bob.keys, key)
	}

	sort.SliceStable(bob.keys, func(i, j int) bool {
		return bob.weights[bob.keys[i]].totalWeight/float64(bob.weights[bob.keys[i]].count) < bob.weights[bob.keys[j]].totalWeight/float64(bob.weights[bob.keys[j]].count)
	})

	for _, key := range bob.keys {
		fmt.Printf("%s: %f\r\n", key, bob.weights[key].totalWeight/float64(bob.weights[key].count))
	}

	sort.SliceStable(bob.keys, func(i, j int) bool {
		return bob.weights[bob.keys[i]].totalWeight < bob.weights[bob.keys[j]].totalWeight
	})

	fmt.Println()

	for _, key := range bob.keys {
		fmt.Printf("%s: %f\r\n", key, bob.weights[key].totalWeight)
	}
}

func (bob *bobTFIDF) GetTerm(data string) string {
	data = strings.ToLower(data)
	for _, key := range bob.keys {
		if strings.Contains(data, key) {
			return key
		}
	}

	return ""
}

func (bob *bobTFIDF) splitTerms(data string) []string {
	output := []string{}
	temp := [defaultMaxTermSize + 1]rune{}
	pos := 0
	for _, d := range data {
		c := unicode.ToLower(d)
		if bob.checkLetter(c) {
			if pos < defaultMaxTermSize {
				temp[pos] = c
				pos++
				temp[pos] = 0
			}
		} else {
			if pos >= bob.minWordLen && pos < defaultMaxTermSize {
				output = append(output, string(temp[:pos]))
			}
			pos = 0
		}
	}

	if pos >= bob.minWordLen && pos < defaultMaxTermSize {
		output = append(output, string(temp[:pos]))
	}

	return output
}

func (bob *bobTFIDF) checkLetter(c rune) bool {
	if bob.wordTypes == AnyWords {
		if ok := bob.wordSeps[c]; !ok {
			return true
		}
	} else {
		if (bob.wordTypes & AlphaWords) != 0 {
			if c >= 'a' && c <= 'z' {
				return true
			}
		}
		if (bob.wordTypes & NumericWords) != 0 {
			if c >= '0' && c <= '9' {
				return true
			}
		}
	}

	return false
}
