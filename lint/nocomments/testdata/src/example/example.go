package example // want "comments are not allowed"

func Example() int { /* want "comments are not allowed" */
	return 1
}

var Value = Example() // want "comments are not allowed"
