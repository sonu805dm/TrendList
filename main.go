package main

import  (
	"fmt"
	"errors"
)

type head *node
type tail *node
type size int

type trendList struct {
	length size
	head head
	tail tail
}

type up struct {
	length int
	head head
	tail tail
}

type down struct {
	length int
	head head
	tail tail
}

type flat struct {
	length int
	head head
	tail tail
}

type trend struct {
	up up
	down down
	flat flat
}

type node struct {
	value int
	trend int
	next *node
	tnext *node // 'tnext' reffers to the node that is imedeatly node of the trend
}



func main() {

}