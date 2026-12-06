// Copyright (c) The Quickware Editor, 2026

package internal

type Offset struct {
	x int64
	y int64
}

type Cursor struct {
	x      int64
	y      int64
	offset Offset
}

func NewCursor() *Cursor {
	cursor := &Cursor{
		x: 0,
		y: 0,
		offset: Offset{
			x: 0,
			y: 0,
		},
	}

	return cursor
}

func (self *Cursor) GetX() int64 {
	return self.x
}

func (self *Cursor) GetY() int64 {
	return self.y
}

func (self *Cursor) GetOffsetX() int64 {
	return self.offset.x
}

func (self *Cursor) GetOffsetY() int64 {
	return self.offset.y
}

func (self *Cursor) ComputeScrollOffset(x_max int64, y_max int64) {
	if y_max > 0 {
		if self.y < self.offset.y {
			self.offset.y = self.y
		}
		if self.y >= self.offset.y+y_max {
			self.offset.y = self.y - y_max + 1
		}
	}

	if x_max > 0 {
		if self.x < self.offset.x {
			self.offset.x = self.x
		}
		if self.x >= self.offset.x+x_max {
			self.offset.x = self.x - x_max + 1
		}
	}
}

func (self *Cursor) From(x int64, y int64) {
	self.x = x
	self.y = y
}

func (self *Cursor) Up(lineSize int64) {
	if self.y > 0 {
		self.y -= 1
	}

	if lineSize < self.x {
		self.x = lineSize
	}
}

func (self *Cursor) Right(lineSize int64) {
	if lineSize > self.x {
		self.x += 1
	}
}

func (self *Cursor) Down(lineSize int64) {
	self.y += 1

	if lineSize < self.x {
		self.x = lineSize
	}
}

func (self *Cursor) Left() {
	if self.x > 0 {
		self.x -= 1
	}
}
