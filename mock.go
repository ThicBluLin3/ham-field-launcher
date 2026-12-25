//go:build mock

package main

import "os"

// Test build: every data source is replaced by the server named in HFL_MOCK.
func init() {
	b := os.Getenv("HFL_MOCK")
	nwsBase, swpcBase, solarURL = b, b, b+"/solar.xml"
	potaURL = b + "/pota"
	sfBase, gitlabBase, githubBase = b, b, b
	radarBase = b
	parksURL = b + "/parks.csv"
	fccBase, callookURL = b+"/uls/", b+"/callook/"
	selfBase = b + "/self/"
	ntpHosts = nil
}
