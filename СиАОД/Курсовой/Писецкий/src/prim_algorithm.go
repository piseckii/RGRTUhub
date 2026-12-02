package src

func prim(V [][]int) map[int]struct{} {
	
	// Создаем  пустые множества
	Vt := make(map[int]struct{})
	Et := make(map[int]struct{})

	// Добавление нулевой вершины в множество Vt
	Vt[0] = struct{}{}

	V_Vt := make(map[int]struct{})
	for i := 1; i < len(V); i++{
		V_Vt[i] = struct{}{}
	}

	for i := 1; i < len(V); i++ {
		//У нас Vt и V_Vt, мы находим минимальное из оставшихся ребер т.е. берем рут и удаляем его  
		//Поиск минимального ребра (v, u)	
		//delete(V_Vt, u)
	}

	return Et
}