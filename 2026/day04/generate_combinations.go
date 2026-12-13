package day04

func GenerateCombinations(alphabet string, length int) <-chan string {
	c := make(chan string)

	// Starting a separate goroutine that will create all the combinations,
	// feeding them to the channel c
	go func(c chan string) {
		defer close(c) // Once the iteration function is finished, we close the channel

		AddLetterIterative(c, "", alphabet, length) // We start by feeding it an empty string
	}(c)

	return c // Return the channel to the calling function
}

// AddLetterRecursive adds a letter to the combination to create a new combination.
// This new combination is passed on to the channel if the combination reached the length.
func AddLetterRecursive(c chan<- string, combo string, alphabet string, length int) {
	// An empty alphabet can't have any patterns.
	if len(alphabet) == 0 {
		return
	}

	// Check if we reached the length limit
	// If so, we just return without adding anything
	if length <= 0 {
		c <- combo

		return
	}

	var newCombo string
	for _, ch := range alphabet {
		newCombo = combo + string(ch)
		AddLetterRecursive(c, newCombo, alphabet, length-1)
	}
}

// AddLetterIterative sends every combination of `length` letters from
// alphabet, to the channel. Order is unspecified.
func AddLetterIterative(c chan<- string, _ string, alphabet string, length int) {
	if length <= 0 {
		// no possible combinations
		return
	}

	runes := []rune(alphabet)
	n := uint64(len(runes))
	if n == 0 {
		return
	}

	// total = n^length -> the total possible combinations to arrange the input alphabet are always alphabetLength^searchLength
	total := uint64(1)
	for range length {
		total *= n
	}

	// allocate the output string once, to avoid allocations on every loop iteration
	// It get's fully overwritten every time anyways.
	out := make([]rune, length)

	for i := uint64(0); i < total; i++ {
		x := i
		// decode i in base n -> e.g.: 3 runes equals base3; 4 runes equals base4
		// Example i=20; alphabet='abc'; length=3
		//   pass=1; j=2; x=20; out[j]=x%n; out[2]=20%3=2; runes[2]='c' -> out after = _ _ c
		//   pass=2; j=1; x=6;  out[j]
		//   pass=3; j=0; x=2
		for j := length - 1; j >= 0; j-- {
			out[j] = runes[x%n]
			x /= n
		}
		c <- string(out)
	}
}
