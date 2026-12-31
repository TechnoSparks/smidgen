package buffer

import "testing"

func TestReloadFromBytes(t *testing.T) {
	buf := NewBufferFromString("old\ncontent\n", "test.txt")
	buf.Insert(Loc{X: 0, Y: 0}, "x")
	if !buf.Modified() {
		t.Fatal("buffer should be modified before reload")
	}
	buf.GetActiveCursor().Loc = Loc{X: 100, Y: 100}

	buf.ReloadFromBytes([]byte("new\r\ncontent\n"))

	if buf.Modified() {
		t.Error("buffer is still modified after reload")
	}
	if buf.Line(0) != "new" || buf.Line(1) != "content" {
		t.Errorf("lines after reload = %q, %q", buf.Line(0), buf.Line(1))
	}
	if buf.Settings["fileformat"] != "dos" {
		t.Errorf("fileformat = %v, want dos", buf.Settings["fileformat"])
	}
	if buf.UndoStack.Len() != 0 || buf.RedoStack.Len() != 0 {
		t.Error("undo/redo history was not cleared")
	}
	cursor := buf.GetActiveCursor()
	if cursor.Y >= buf.LinesNum() || cursor.X > len(buf.Line(cursor.Y)) {
		t.Errorf("cursor was not relocated: %+v", cursor.Loc)
	}
}
