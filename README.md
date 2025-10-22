This code :

1. Reads a GitHub username from stdin.
2. Trims whitespace/newline.
3. Shows a three-dot wait animation using time.Sleep.
4. Calls the GitHub public events API for that user.
5. Decodes the JSON response into a Go structure.
6. Prints up to 5 recent events (type + repo name).
