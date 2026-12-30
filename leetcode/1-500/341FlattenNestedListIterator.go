package leetcode

// NestedInteger is the local representation shared with the Mini Parser problem.
// Its zero value is an empty list.
type NestedInteger struct {
	value    int
	integer  bool
	children []*NestedInteger
}

func (item NestedInteger) IsInteger() bool {
	return item.integer
}

func (item NestedInteger) GetInteger() int {
	return item.value
}

func (item *NestedInteger) SetInteger(value int) {
	*item = NestedInteger{value: value, integer: true}
}

func (item *NestedInteger) Add(element NestedInteger) {
	item.integer = false
	item.children = append(item.children, &element)
}

func (item NestedInteger) GetList() []*NestedInteger {
	return item.children
}

type NestedIterator struct {
	Raw []*NestedInteger
	idx int
}

func Constructor3(nestedList []*NestedInteger) *NestedIterator {
	raw := make([]*NestedInteger, 0)
	deepTraverse(nestedList, &raw)
	return &NestedIterator{
		Raw: raw,
		idx: 0,
	}
}

func deepTraverse(nestedList []*NestedInteger, raw *[]*NestedInteger) {
	for idx, ele := range nestedList {
		if ele.IsInteger() {
			*raw = append(*raw, nestedList[idx])
			continue
		}
		deepTraverse(ele.GetList(), raw)
	}
}

func (this *NestedIterator) Next() int {
	r := this.Raw[this.idx].GetInteger()
	this.idx++
	return r
}

func (this *NestedIterator) HasNext() bool {
	return this.idx < len(this.Raw)
}
