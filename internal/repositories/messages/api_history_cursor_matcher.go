package messagesrepo

import (
	"fmt"

	"go.uber.org/mock/gomock"
)

var _ gomock.Matcher = CursorMatcher{}

// CursorMatcher is intended to be used only in tests.
type CursorMatcher struct {
	c Cursor
}

func NewCursorMatcher(c Cursor) CursorMatcher {
	return CursorMatcher{c: c}
}

func (cm CursorMatcher) Matches(x any) bool {
	v, ok := x.(*Cursor)
	if !ok {
		return false
	}

	if cm.c.LastCreatedAt.Equal(v.LastCreatedAt) && cm.c.PageSize == v.PageSize {
		return true
	}

	return false
}

func (cm CursorMatcher) String() string {
	return fmt.Sprintf("{ps=%d, last_created_at=%d}", cm.c.PageSize, cm.c.LastCreatedAt.UnixNano())
}
