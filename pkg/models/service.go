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


func FindAllPaths(graph *Graph) [][]*Room {
	if graph.Start == nil || graph.End == nil {
		return [][]*Room{}
	}
	
	allPaths := [][]*Room{}
	queue := [][]*Room{{graph.Start}}
	
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		lastRoom := path[len(path)-1]
		
		if lastRoom == graph.End {
			newPath := make([]*Room, len(path))
			copy(newPath, path)
			allPaths = append(allPaths, newPath)
			continue
		}
		
		for _, nextRoom := range lastRoom.Links {
			if !roomInPath(path, nextRoom) {
				newPath := append([]*Room{}, path...)
				newPath = append(newPath, nextRoom)
				queue = append(queue, newPath)
			}
		}
	}
	
	return allPaths
}

func roomInPath(path []*Room, room *Room) bool {
	for _, r := range path {
		if r == room {
			return true
		}
	}
	return false
}

func GetPathsSorted(graph *Graph) [][]*Room {
    allPaths := FindAllPaths(graph)
    sort.Slice(allPaths, func(i, j int) bool {
        return len(allPaths[i]) < len(allPaths[j])
    })
    return allPaths
}