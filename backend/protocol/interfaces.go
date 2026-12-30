package protocol

// MessageUp is a message from the frontend to the backend
type MessageUp interface {
	isMessageUp()
}

// MessageDown is a message from the backend to the frontend
type MessageDown interface {
	isMessageDown()
}
