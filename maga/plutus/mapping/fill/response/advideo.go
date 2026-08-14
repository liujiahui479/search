package response

func GetAmAdVideoExp(ev string) string {
	adVideoExpMap := map[string]string{
		"1": "4",
		"2": "0",
	}

	if v, ok := adVideoExpMap[ev]; ok {
		return v
	}
	return "0"
}
