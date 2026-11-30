package main

import (
	"fmt"

	"golang.org/x/tour/tree"
)

func Walk(t *tree.Tree, ch chan int) {
	helpFunc(t, ch, nil)
}

func Same(t1, t2 *tree.Tree) bool {
	ch1 := make(chan int)
	ch2 := make(chan int)
	quit := make(chan int)
	defer close(quit)
	go func() {
		helpFunc(t1, ch1, quit)
		close(ch1)
	}()
	go func() {
		helpFunc(t2, ch2, quit)
		close(ch2)
	}()
	for {
		v1, ok1 := <-ch1
		v2, ok2 := <-ch2
		if ok1 == false && ok2 == false {
			return true
		}
		if ok1 != ok2 {
			return false
		}
		if v1 != v2 {
			return false
		}
	}
}
func helpFunc(t *tree.Tree, ch, quit chan int) {
	if t == nil {
		return
	}
	if t.Left != nil {
		helpFunc(t.Left, ch, quit)
	}
	select {
	case ch <- t.Value:

	case <-quit:
		return
	}
	if t.Right != nil {
		helpFunc(t.Right, ch, quit)
	}
}
func main() {
	t1 := &tree.Tree{Value: 10}
	t1.Left = &tree.Tree{nil, 5, &tree.Tree{nil, 7, nil}}
	t2 := &tree.Tree{Value: 10}
	t2.Left = &tree.Tree{Value: 5, Right: &tree.Tree{Value: 7}}
	fmt.Println(Same(tree.New(1), tree.New(1)), Same(tree.New(1), tree.New(2)), Same(t1, t2))
}
