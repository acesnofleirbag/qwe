// Copyright (c) The Quickware Editor, 2026

package internal

type Finder struct {
	mode  int
	query string
}

func NewFinder() *Finder {
	finder := &Finder{
		mode:  ActionMode__Forward,
		query: "",
	}

	return finder
}

func (self *Finder) FindForward() {}

func (self *Finder) FindBackward() {}
