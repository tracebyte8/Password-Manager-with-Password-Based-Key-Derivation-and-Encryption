package main

type pass struct {
	service  string
	password []byte
	salt     []byte
}

type account struct {
	id              int
	username        string
	passwordaccount string
	passwords       []pass
}
