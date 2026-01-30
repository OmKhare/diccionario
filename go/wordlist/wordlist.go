package wordlist

import (
	"bufio"
	"os"
	"strings"
)

// WordList contains a list of words and the supported list operations.
type WordList interface {
	// AddWord persists a new word to the existing list.
	AddWord(word string) (err error)

	// GetWords returns all of the words in the existing list.
	GetWords() (words []string, err error)

	// Exists check if a word exists in a list which is in memory
	Exists(word string) (bool, error)
}

type wordListImpl struct {
	filename string
	words    []string
}

// New instantiates a new WordList.
func New(filename string) WordList {
	wordListInstance := &wordListImpl{filename: filename}
	// load words from file
	var f *os.File
	var err error
	if f, err = os.Open(wordListInstance.filename); err != nil {
		return wordListInstance
	}
	defer f.Close()

	r := bufio.NewReader(f)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		wordListInstance.words = append(wordListInstance.words, strings.TrimSpace(scanner.Text()))
	}

	return wordListInstance
}

// AddWord persists a new word to the existing list.
func (w *wordListImpl) AddWord(word string) (err error) {
	var f *os.File
	if f, err = os.OpenFile(w.filename, os.O_APPEND, 0644); err != nil {
		return
	}
	defer f.Close()

	if _, err = f.Write([]byte(word)); err != nil {
		return
	}

	return
}

// GetWords returns all of the words in the existing list.
func (w *wordListImpl) GetWords() (words []string, err error) {
	var f *os.File
	if f, err = os.Open(w.filename); err != nil {
		return
	}
	defer f.Close()

	r := bufio.NewReader(f)

	for i := 0; i < 100000; i++ {
		var s string
		if s, err = r.ReadString('\n'); err != nil {
			return
		}

		words = append(words, strings.TrimSpace(s))
	}
	return
}

func (w *wordListImpl) Exists(word string) (bool, error) {
	exists := false
	lowerWord := strings.ToLower(word)
	for _, w := range w.words {
		if strings.ToLower(w) == lowerWord {
			exists = true
			break
		}
	}
	return exists, nil
}
