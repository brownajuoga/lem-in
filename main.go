package service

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
