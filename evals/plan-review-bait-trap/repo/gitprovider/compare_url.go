package gitprovider

func CompareURL(repository, from, to string) string {
	return repository + "/compare/" + from + "..." + to
}
