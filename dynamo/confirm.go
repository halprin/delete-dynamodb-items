package dynamo

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// confirmDeletion asks the user to confirm the deletion unless autoConfirm
// is set (via the --yes CLI option).  Only an explicit "y" or "yes"
// (case-insensitive) confirms; anything else, including EOF, aborts.
func confirmDeletion(in io.Reader, out io.Writer, tableName string, autoConfirm bool) bool {
	if autoConfirm {
		return true
	}

	fmt.Fprintf(out, "Are you sure you want to delete all items in table %q? [y/N]: ", tableName)

	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && answer == "" {
		return false
	}

	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}
