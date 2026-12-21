package external

import "testing"

func TestExtractAndParseRoutes(t *testing.T) {
	html := `<html><script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"naviSearchParam":{"featureInfoList":[{"edgeInfoList":[{},{}]}]}}}}</script></html>`
	data, err := extractJSONData(html)
	if err != nil {
		t.Fatal(err)
	}
	routes, err := parseRoutes(data)
	if err != nil || len(routes) != 1 || len(routes[0].EdgeInfoList) != 2 {
		t.Fatalf("routes = %+v, err = %v", routes, err)
	}
	if _, err := extractJSONData("<html></html>"); err == nil {
		t.Error("want error for page without data")
	}
}
