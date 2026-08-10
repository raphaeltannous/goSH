package completion

import (
	"io/fs"
	"os"
	"slices"
	"strings"
)

type Completion struct {
	letters map[rune]*Completion
	isWord  bool
}

func NewCompletion() *Completion {
	return &Completion{
		letters: make(map[rune]*Completion),
		isWord:  false,
	}
}

func (t *Completion) PopulateDirectory(directory string) {
	fileSystem := os.DirFS(directory)

	entries, _ := fs.ReadDir(fileSystem, ".")
	for _, entry := range entries {
		if entry.IsDir() {
			t.Add(entry.Name() + "/")
		} else {
			t.Add(entry.Name())
		}
	}
}

func (t *Completion) PopulatePath() {
	userPath := os.Getenv("PATH")
	directories := strings.Split(userPath, ":")
	fileSystems := make([]fs.FS, 0)

	for _, directory := range directories {
		info, err := os.Stat(directory)
		if err != nil {
			continue
		}

		if info.IsDir() {
			fileSystems = append(fileSystems, os.DirFS(directory))
		}
	}

	for _, fileSystem := range fileSystems {
		fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
			if !d.IsDir() {
				t.Add(path)
			}

			return nil
		})
	}
}

func (t *Completion) Add(word string) {
	current := t
	for _, char := range word {
		if current.letters[char] == nil {
			current.letters[char] = NewCompletion()
		}

		current = current.letters[char]
	}

	current.isWord = true
}

func (t *Completion) SuggestedWords(word string) []string {
	result := make([]string, 0)

	current := t
	for _, char := range word {
		if current.letters[char] == nil {
			return []string{}
		}

		current = current.letters[char]
	}

	if current.isWord {
		result = append(result, word)
	}

	var dfs func(previous string, trie *Completion)
	dfs = func(previous string, trie *Completion) {
		for char, nextTrie := range trie.letters {
			if nextTrie != nil {
				if nextTrie.isWord {
					result = append(result, previous+string(char))
				}

				dfs(previous+string(char), nextTrie)
			}
		}
	}
	dfs(word, current)

	slices.Sort(result)

	return result
}
