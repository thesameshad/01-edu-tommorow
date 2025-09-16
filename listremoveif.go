package student

func ListRemoveIf(l *List, data_ref interface{}) {
	if CompStr(l.Head.Data, data_ref) {
		l.Head = l.Head.Next
	}
	current := l.Head

	for current.Next != nil {
		if CompStr(current.Next.Data, data_ref) {
			current.Next = current.Next.Next
		} else {
			current = current.Next
		}
	}
}
