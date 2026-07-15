package main

import (
	"fmt"
	"os"
	"os/exec"
)

//Writing to file

/*import (
	"fmt"
	"os"
)

func writeFile() {
	data := []byte("My name is")
	err := os.WriteFile("test.txt", data, 0601)

	if err != nil {
		fmt.Println(err)
	}
}

func readFile() {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))
}

func appendFile() {
	f, err := os.OpenFile("test.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	_, err = f.WriteString(" Malika")

}

func main() {
	writeFile()
	appendFile()
}*/

//executeing shel command

func main() {
	c := exec.Command("ssh", "-t", "kart", "top")
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr

	err := c.Run()

	if err != nil {
		fmt.Println("errorrrrr: ", err)
	}
}
