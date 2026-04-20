package main

import (
	"errors"
	"fmt"
)

type head *node
type tail *node
type length int

type trendList struct {
	length length
	head head
	tail tail
	trend trends
}

type trendField struct {
	length int
	head head
	tail tail
}

type trends struct {
	up trendField
	down trendField
	flat trendField
}

type specialProperty struct {
	trend int
	delta int // captures the difference betweent the data of cureent value and previous value
	spike bool
}

type node struct {
	data int
	property specialProperty // 'trend' is -1 -> down, 0 -> flat and +1 -> up
	next *node
	tnext *node // 'tnext' reffers to the node that is imedeatly node of the trend
}

func newList() *trendList {
	t := trendField {
		length: 0,
		head: nil,
		tail: nil,
	}

	return &trendList{
		length: 0,
		head: nil,
		tail: nil,
		trend: trends{
			up: t,
			down: t,
			flat: t,
		},
	}
}

var threshold int
func spike(data int) bool {
	if data > threshold {
		return true
	}

	return false
}

var valueSlice []int // stores all the data as list

// core operations
func (l *trendList) insert(data int) {
	node := node {
		data: data,
		property: specialProperty{
			trend: 0,
			delta: 0,
			spike: false,
		},
		next: nil,
		tnext: nil,
	}

	valueSlice = append(valueSlice, node.data)

	if l.head == nil {
		node.property.spike = spike(node.data)
		l.head = &node
		l.tail = l.tail

		l.length++
	} else {
		// to determine current trend
		var t int
		if node.data < l.tail.data {
			t = -1
		} else if node.data == l.tail.data {
			t = 0
		} else {
			t = +1
		}

		node.property.trend = t
		node.property.delta = node.data - l.tail.data
		node.property.spike = spike(node.data)

		l.tail.next = &node
		l.tail = &node

		l.length++
	}

	// adgusting trend lists and trend chain
	switch node.property.trend {
		case -1:
			if l.trend.down.head != nil {
				l.trend.down.head = &node
				l.trend.down.tail = &node
				l.trend.down.length++
			} else {
				l.trend.down.tail.tnext = &node
				l.trend.down.tail = &node
				l.trend.down.length++
			}
		case 0:
			if l.trend.flat.head != nil {
				l.trend.flat.head = &node
				l.trend.flat.tail = &node
				l.trend.flat.length++
			} else {
				l.trend.flat.tail.tnext = &node
				l.trend.flat.tail = &node
				l.trend.flat.length++
			}
		default:
			if l.trend.up.head != nil {
				l.trend.up.head = &node
				l.trend.up.tail = &node
				l.trend.up.length++
			} else {
				l.trend.up.tail.tnext = &node
				l.trend.up.tail = &node
				l.trend.up.length++
			}
	}

}

func (l *trendList) size() length {
	return l.length
}

func (l *trendList) isEmpty() bool {
	if l == nil {
		return true
	}

	return false
}

// basic acess and  traversal methods
func (l *trendList) getAllValues() []int {
	return valueSlice
}

var idx = 1;
func (l *trendList) traverse() int {
	defer func ()  {
		if r := recover(); r != nil {
			fmt.Println(r)
		}
	} ()

	if idx > int(l.length) {
		panic(errors.New("NoMoreValueInList - Error"))
	}

	value := valueSlice[idx - 1]

	return value
}

// utility and maintenance
func (l *trendList) clear() {
	l = nil
}

func main() {

}