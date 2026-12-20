package main

import "fmt"

func SafeWrite(m map[string]int, key string, value int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паника %v", r)
		}
	}()
	m[key] = value
	return nil
}

func main() {
	m := make(map[string]int)
	m["alex"] = 19
	err := SafeWrite(m, "alex", 19)
	fmt.Println(err)
	var pan map[string]int
	err = SafeWrite(pan, "bob", 20)
	fmt.Println(err)
}
