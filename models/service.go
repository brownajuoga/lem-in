package service

type Room struct{
	Name string
	Links []*Room
	x, y int
}

type Graph struct{
	Rooms map[string]*Room
	Start *Room
	End *Room
}