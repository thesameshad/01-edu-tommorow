package student

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	if l == nil {
		return nil
	}
	for current := l; current.Next != nil; current = current.Next {
		for node := l; node.Next != nil; node = node.Next {
			if node.Data > node.Next.Data {
				node.Data, node.Next.Data = node.Next.Data, node.Data
			}
		}
	}
	return l
}
