package cli

func Audit(c Client, args []string) error {
	var out any
	err := c.Do("GET", "/api/v1/audit-events", nil, &out)
	if err == nil {
		err = Print(out)
	}
	return err
}
