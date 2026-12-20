package main

import (
	"errors"
	"fmt"
)

func open(name string) {
	fmt.Println("открыл", name)
}

func closeFile(name string) error {
	return errors.New("не удалось закрыть " + name)
}

func readFile(name string) error {
	return errors.New("не удалось прочитать " + name)
}

func processOne(name string) (err error) {
	open(name)
	defer func() {
		errclose := closeFile(name)
		if errclose != nil {
			err2 := fmt.Errorf("ошибка при закрытии: %w", errclose)
			err = errors.Join(err, err2)
		}
	}()
	errread := readFile(name)
	if errread != nil {
		err = fmt.Errorf("ошибка при чтении: %w", errread)
		return err
	}
	return nil
}

func main() {
	err := processOne("a.txt")
	if err != nil {
		fmt.Println(err)
	}
}
