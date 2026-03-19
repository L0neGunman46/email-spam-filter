package main

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
)

type Bow map[string]int

func parseStr(strData string) []string {
	tokens := strings.Fields(strData)
	for i, token := range tokens {
		tokens[i] = strings.ToUpper(token)
	}
	return tokens

}

func addFileToBow(filePath string, bag Bow) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}
	tokens := parseStr(string(data))
	for _, token := range tokens {
		bag[token] += 1
	}
	return nil
}

func addDirToBow(path string, bow Bow) error {
	return filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() || !d.IsDir() && d.Name() != "Summary.txt" {
			err = addFileToBow(path, bow)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func getTotalCount(bow Bow) float64 {
	totalCount := 0
	for w := range bow {
		totalCount += bow[w]
	}
	return float64(totalCount)
}

func classifyFile(path string, ham Bow, spam Bow) (float64, float64, error) {
	hamCount := getTotalCount(ham)
	spamCount := getTotalCount(spam)
	totalCount := hamCount + spamCount

	pathBow := Bow{}
	err := addFileToBow(path, pathBow)
	if err != nil {
		return 0, 0, err
	}

	dp := 0.0
	ham_dp := 0.0
	spam_dp := 0.0

	hamP := math.Log(float64(hamCount) / totalCount)
	spamP := math.Log(float64(spamCount) / totalCount)

	for token := range pathBow {
		if spam[token] != 0 {
			spam_dp += math.Log(float64(spam[token]) / spamCount)
		}
		if ham[token] != 0 {
			ham_dp += math.Log(float64(ham[token]) / hamCount)
		}
		n := spam[token] + ham[token]
		if n != 0 {
			dp += math.Log(float64(n) / totalCount)
		}
	}

	return (spam_dp + spamP - dp), (ham_dp + hamP - dp), nil
}

func main() {
	ham := Bow{}
	err := addDirToBow("enron/enron1/ham", ham)
	if err != nil {
		panic(err)
	}

	spam := Bow{}
	err = addDirToBow("enron/enron1/spam", spam)
	if err != nil {
		panic(err)
	}

	hamCount := 0
	spamCount := 0
	err = filepath.WalkDir("./enron/enron1/ham", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() || !d.IsDir() && d.Name() != "Summary.txt" {
			spamP, hamP, err := classifyFile(path, ham, spam)
			if err != nil {
				panic(err)
			}
			if spamP > hamP {
				// fmt.Printf("SPAM => %v\n", path)
				spamCount += 1
			} else {
				// fmt.Printf("HAM => %v\n", path)
				hamCount += 1
			}
		}
		return nil
	})

	fmt.Printf("SpamCount => %v\nHamCount => %v\n", spamCount, hamCount)
	if err != nil {
		panic(err)
	}

}
