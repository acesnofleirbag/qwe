// Copyright (c) The Quickware Editor, 2026

package internal

type Line struct {
	num  int64
	data []rune
	prev *Line
	next *Line
}

func NewLine(numline int64) Line {
	return Line{
		num:  numline,
		data: make([]rune, 0),
		prev: nil,
		next: nil,
	}
}

func (self *Line) GetNum() int64 {
	return self.num
}

func (self *Line) GetData() []rune {
	return self.data
}

func (self *Line) GetSize() int64 {
	return int64(len(self.data))
}

func (self *Line) GetPrev() *Line {
	return self.prev
}

func (self *Line) GetNext() *Line {
	return self.next
}
