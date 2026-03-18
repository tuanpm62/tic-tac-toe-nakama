package api

// Mark The marks available in the game.
type Mark int32

const (
	// Mark_MARK_UNSPECIFIED No mark specified. Unused.
	Mark_MARK_UNSPECIFIED Mark = 0
	// Mark_MARK_X X (Cross).
	Mark_MARK_X Mark = 1
	// Mark_MARK_O O (Nought).
	Mark_MARK_O Mark = 2
)

// OpCode The complete set of opcodes used for communication between clients and server.
type OpCode int32

const (
	// OpCode_OPCODE_UNSPECIFIED No opcode specified. Unused.
	OpCode_OPCODE_UNSPECIFIED OpCode = 0
	// OpCode_OPCODE_START New game round starting.
	OpCode_OPCODE_START OpCode = 1
	// OpCode_OPCODE_UPDATE Update to the state of an ongoing round.
	OpCode_OPCODE_UPDATE OpCode = 2
	// OpCode_OPCODE_DONE A game round has just completed.
	OpCode_OPCODE_DONE OpCode = 3
	// OpCode_OPCODE_MOVE A move the player wishes to make and sends to the server.
	OpCode_OPCODE_MOVE OpCode = 4
	// OpCode_OPCODE_REJECTED Move was rejected.
	OpCode_OPCODE_REJECTED OpCode = 5
	// OpCode_OPCODE_OPPONENT_LEFT Opponent has left the game.
	OpCode_OPCODE_OPPONENT_LEFT OpCode = 6
	// OpCode_OPCODE_INVITE_AI Invite AI player to join instead of the opponent who left the game.
	OpCode_OPCODE_INVITE_AI OpCode = 7
)

// Start Message data sent by server to clients representing a new game round starting.
type Start struct {
	// The current state of the board.
	Board []Mark `json:"board,omitempty"`
	// The assignments of the marks to players for this round.
	Marks map[string]Mark `json:"marks,omitempty"`
	// Whose turn it is to play.
	Mark Mark `json:"mark,omitempty"`
	// The deadline time by which the player must submit their move, or forfeit.
	Deadline int64 `json:"deadline,omitempty"`
}

// Update A game state update sent by the server to clients.
type Update struct {
	// The current state of the board.
	Board []Mark `json:"board,omitempty"`
	// Whose turn it is to play.
	Mark Mark `json:"mark,omitempty"`
	// The deadline time by which the player must submit their move, or forfeit.
	Deadline int64 `json:"deadline,omitempty"`
}

// Done Complete game round with winner announcement.
type Done struct {
	// The final state of the board.
	Board []Mark `json:"board,omitempty"`
	// The winner of the game, if any. Unspecified if it's a draw.
	Winner Mark `json:"winner,omitempty"`
	// Winner board positions, if any. Used to display the row, column, or diagonal that won the game.
	// May be empty if it's a draw or the winner is by forfeit.
	WinnerPositions []int32 `json:"winner_positions,omitempty"`
	// Next round start time.
	NextGameStart int64 `json:"next_game_start,omitempty"`
}

// Move A player intends to make a move.
type Move struct {
	// The position the player wants to place their mark in.
	Position int32 `json:"position,omitempty"`
}

// RpcFindMatchRequest Payload for an RPC request to find a match.
type RpcFindMatchRequest struct {
	// User can choose whether to play with AI
	Ai bool `json:"ai,omitempty"`
}

// RpcFindMatchResponse Payload for an RPC response containing match IDs the user can join.
type RpcFindMatchResponse struct {
	// One or more matches that fit the user's request.
	MatchIds []string `json:"match_ids,omitempty"`
}
