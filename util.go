package main

import (
	"sort"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

func itoa(i int) string      { return strconv.Itoa(i) }
func sortStrings(s []string) { sort.Strings(s) }

// parseRef turns "apps/v1/deployments" or "v1/pods" (core group) into a GVR.
func parseRef(ref string) schema.GroupVersionResource {
	p := strings.Split(ref, "/")
	if len(p) == 2 {
		return schema.GroupVersionResource{Version: p[0], Resource: p[1]}
	}
	return schema.GroupVersionResource{Group: p[0], Version: p[1], Resource: p[2]}
}
