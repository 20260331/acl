package core

func decisionCacheKey(rule, resource string) string {
	return rule + ":" + resource
}
