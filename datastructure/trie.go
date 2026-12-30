package datastructure

// 只支持 a-z。
type TrieNode struct {
	Count    int // word frequency
	Children []*TrieNode
}

func NewTrieNode() *TrieNode {
	return &TrieNode{Children: make([]*TrieNode, 26)}
}

func (trie *TrieNode) Insert(str string) {
	if trie == nil {
		return
	}
	for i := range len(str) {
		if str[i] < 'a' || str[i] > 'z' {
			return
		}
	}

	walker := trie
	for i := range len(str) {
		if len(walker.Children) == 0 {
			walker.Children = make([]*TrieNode, 26)
		}
		index := str[i] - 'a'
		if walker.Children[index] == nil {
			walker.Children[index] = NewTrieNode()
		}
		walker = walker.Children[index]
	}
	walker.Count++
}

func (trie *TrieNode) Search(str string) int {
	walker := trie
	for i := range len(str) {
		letter := str[i]
		if walker == nil || letter < 'a' || letter > 'z' || int(letter-'a') >= len(walker.Children) {
			return 0
		}
		walker = walker.Children[letter-'a']
	}
	if walker == nil {
		return 0
	}
	return walker.Count
}
