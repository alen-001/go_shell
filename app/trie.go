package main
type TrieNode struct{
	children map[rune]*TrieNode
	end bool
}
type Trie struct{
	root *TrieNode
}
func Constructor() Trie{
	return Trie{
		root:&TrieNode{
			children: make(map[rune]*TrieNode),
			end: false,
		},
	}
	//eqivalent of
	// t:=Trie{};
	// node:=TrieNode{}
	// node.children=make(map[rune]*TrieNode)
	// node.end=false
	// t.root=&node
	// return  t;
	
}
func (t *Trie) Insert(word string)  {
	node :=t.root
    for _,ch:=range(word){
		if _,ok:=node.children[ch];!ok{
			node.children[ch]=&TrieNode{children: make(map[rune]*TrieNode)}
		}
		node=node.children[ch]
	}
	node.end=true
}


func (t *Trie) Search(word string) bool {
    node:=t.root
	for _,ch:=range(word){
		if _,ok:=node.children[ch];!ok{
			return false
		}
		node=node.children[ch]
	}
	return node.end
}


func (t *Trie) StartsWith(prefix string) bool {
    node:=t.root
	for _,ch:=range(prefix){
		if _,ok:=node.children[ch];!ok{
			return false
		}
		node=node.children[ch]
	}
	return true
}
func (t *Trie) Suggestions(prefix string)[]string{
	node:=t.root
	for _,ch:=range(prefix){
		if _,ok:=node.children[ch];!ok{
			return []string{} //prefix not found bell sound
		}
		node=node.children[ch]
	}
	var results []string;
	t.dfs(node,prefix,&results);
	return results
}
func (t *Trie) dfs(node * TrieNode,prefix string,res *[]string){
	if node.end{
		*res=append(*res,prefix)
	}
	for ch,child:=range(node.children){
		t.dfs(child,prefix+string(ch),res)
	}
}
