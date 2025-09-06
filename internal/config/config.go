package config

type App struct {
	Port        int
	TotalNodes  int
	CurrentNode int
}

var NewApp = App{
	Port:        9002,
	TotalNodes:  3,
	CurrentNode: 2,
}

var NodesMap = map[uint32]int{
	0: 9000,
	1: 9001,
	2: 9002,
}
