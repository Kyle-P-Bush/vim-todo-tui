package vim

type VimCommand int

const (
	CmdNone VimCommand = iota
	CmdMoveUp
	CmdMoveDown
	CmdMoveLeft
	CmdMoveRight
	CmdEnterInsert
	CmdAppend
	CmdAppendEnd
	CmdExitInsert
	CmdDeleteChar
	CmdDeleteLine
	CmdYank
	CmdPaste
	CmdToggleComplete
	CmdAddAbove
	CmdAddBelow
	CmdMoveToLineStart
	CmdMoveToLineEnd
	CmdMoveWordStart
	CmdMoveWordEnd
	CmdDeleteWord
	CmdGoToFirst
	CmdGoToLast
)
