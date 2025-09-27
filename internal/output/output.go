package output

import "fmt"

func OutputStream(res string) {
	fmt.Println(res)
}

func OutputFile(filename string, res []string, isOne bool) {
	if !isOne {
		for _, r := range res {
			fmt.Printf("%s:%s\n", filename, r)
		}
	} else {
		for _, r := range res {
			fmt.Println(r)
		}
	}
}
