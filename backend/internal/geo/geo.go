package geo

import (
	"strings"
)

type Coordinates struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

var regionCoords = map[string]Coordinates{
	// AWS Regions
	"us-east-1":      {Lat: 37.9268, Lon: -78.0249},
	"us-east-2":      {Lat: 40.4173, Lon: -82.9071},
	"us-west-1":      {Lat: 37.3382, Lon: -121.8863},
	"us-west-2":      {Lat: 45.5231, Lon: -122.6765},
	"ca-central-1":   {Lat: 45.5017, Lon: -73.5673},
	"eu-west-1":      {Lat: 53.3501, Lon: -6.2662},
	"eu-west-2":      {Lat: 51.5074, Lon: -0.1278},
	"eu-west-3":      {Lat: 48.8566, Lon: 2.3522},
	"eu-central-1":   {Lat: 50.1109, Lon: 8.6821},
	"eu-north-1":     {Lat: 59.3293, Lon: 18.0686},
	"eu-south-1":     {Lat: 45.4642, Lon: 9.1900},
	"ap-southeast-1": {Lat: 1.3521, Lon: 103.8198},
	"ap-southeast-2": {Lat: -33.8688, Lon: 151.2093},
	"ap-northeast-1": {Lat: 35.6762, Lon: 139.6503},
	"ap-northeast-2": {Lat: 37.5665, Lon: 126.9780},
	"ap-south-1":     {Lat: 19.0760, Lon: 72.8777},
	"sa-east-1":      {Lat: -23.5505, Lon: -46.6333},
	"me-south-1":     {Lat: 26.0667, Lon: 50.5577},
	"af-south-1":     {Lat: -33.9249, Lon: 18.4241},

	// Azure Regions
	"eastus":             {Lat: 37.3719, Lon: -79.8164},
	"eastus2":            {Lat: 36.6681, Lon: -78.3889},
	"westus":             {Lat: 37.7833, Lon: -122.4167},
	"westus2":            {Lat: 47.2330, Lon: -119.8520},
	"westus3":            {Lat: 33.4484, Lon: -112.0740},
	"centralus":          {Lat: 41.5908, Lon: -93.6208},
	"northcentralus":     {Lat: 41.8819, Lon: -87.6278},
	"southcentralus":     {Lat: 29.4167, Lon: -98.5000},
	"canadacentral":      {Lat: 43.6532, Lon: -79.3832},
	"canadaeast":         {Lat: 46.8139, Lon: -71.2080},
	"westeurope":         {Lat: 52.3667, Lon: 4.9000},
	"northeurope":        {Lat: 53.3331, Lon: -6.2489},
	"uksouth":            {Lat: 51.5074, Lon: -0.1278},
	"ukwest":             {Lat: 53.4808, Lon: -2.2426},
	"francecentral":      {Lat: 48.8566, Lon: 2.3522},
	"germanywestcentral": {Lat: 50.1109, Lon: 8.6821},
	"southeastasia":      {Lat: 1.3521, Lon: 103.8198},
	"eastasia":           {Lat: 22.2855, Lon: 114.1577},
	"australiaeast":      {Lat: -33.8688, Lon: 151.2093},
	"japaneast":          {Lat: 35.6762, Lon: 139.6503},
	"koreacentral":       {Lat: 37.5665, Lon: 126.9780},
	"centralindia":       {Lat: 18.5204, Lon: 73.8567},
	"brazilsouth":        {Lat: -23.5505, Lon: -46.6333},
	"southafricanorth":   {Lat: -26.2041, Lon: 28.0473},
	"uaenorth":           {Lat: 25.2048, Lon: 55.2708},

	// Google Cloud Regions
	"us-central1":             {Lat: 41.2619, Lon: -95.8608},
	"us-east1":                {Lat: 33.1960, Lon: -80.0131},
	"us-east4":                {Lat: 39.0438, Lon: -77.4874},
	"us-west1":                {Lat: 45.5946, Lon: -121.1787},
	"us-west2":                {Lat: 34.0522, Lon: -118.2437},
	"northamerica-northeast1": {Lat: 45.5017, Lon: -73.5673},
	"europe-west1":            {Lat: 50.4478, Lon: 3.8198},
	"europe-west2":            {Lat: 51.5074, Lon: -0.1278},
	"europe-west3":            {Lat: 50.1109, Lon: 8.6821},
	"europe-west4":            {Lat: 53.4386, Lon: 6.8355},
	"europe-north1":           {Lat: 60.5693, Lon: 27.1878},
	"asia-east1":              {Lat: 24.0517, Lon: 120.5162},
	"asia-east2":              {Lat: 22.3193, Lon: 114.1694},
	"asia-northeast1":         {Lat: 35.6762, Lon: 139.6503},
	"asia-southeast1":         {Lat: 1.3521, Lon: 103.8198},
	"asia-south1":             {Lat: 19.0760, Lon: 72.8777},
	"australia-southeast1":    {Lat: -33.8688, Lon: 151.2093},
	"southamerica-east1":      {Lat: -23.5505, Lon: -46.6333},

	// GitHub (HQ San Francisco + Points of Presence)
	"github-global": {Lat: 37.7749, Lon: -122.4194},
	"github-us":     {Lat: 38.9072, Lon: -77.0369},
	"github-eu":     {Lat: 52.3676, Lon: 4.9041},
	"github-ap":     {Lat: 35.6762, Lon: 139.6503},

	// GitLab
	"gitlab-global": {Lat: 37.3382, Lon: -121.8863},
	"gitlab-us":     {Lat: 37.7749, Lon: -122.4194},
	"gitlab-eu":     {Lat: 50.1109, Lon: 8.6821},

	// Cloudflare (Edge POPs)
	"cloudflare-global": {Lat: 37.7749, Lon: -122.4194},
	"cloudflare-ams":    {Lat: 52.3676, Lon: 4.9041},
	"cloudflare-sin":    {Lat: 1.3521, Lon: 103.8198},
	"cloudflare-lax":    {Lat: 34.0522, Lon: -118.2437},
	"cloudflare-iad":    {Lat: 38.9531, Lon: -77.4565},
	"cloudflare-lhr":    {Lat: 51.5074, Lon: -0.1278},
	"cloudflare-fra":    {Lat: 50.1109, Lon: 8.6821},
	"cloudflare-nrt":    {Lat: 35.6762, Lon: 139.6503},
	"cloudflare-syd":    {Lat: -33.8688, Lon: 151.2093},
	"cloudflare-gru":    {Lat: -23.5505, Lon: -46.6333},
}

func GetCoordinates(provider, region string) (float64, float64) {
	key := strings.ToLower(strings.TrimSpace(region))
	if coords, ok := regionCoords[key]; ok {
		return coords.Lat, coords.Lon
	}

	// Try matching substrings
	for r, coords := range regionCoords {
		if strings.Contains(key, r) || strings.Contains(r, key) {
			return coords.Lat, coords.Lon
		}
	}

	// Provider-specific default fallback anchor
	switch strings.ToLower(provider) {
	case "aws":
		return regionCoords["us-east-1"].Lat, regionCoords["us-east-1"].Lon
	case "azure":
		return regionCoords["eastus"].Lat, regionCoords["eastus"].Lon
	case "google", "gcp":
		return regionCoords["us-central1"].Lat, regionCoords["us-central1"].Lon
	case "github":
		return regionCoords["github-global"].Lat, regionCoords["github-global"].Lon
	case "gitlab":
		return regionCoords["gitlab-global"].Lat, regionCoords["gitlab-global"].Lon
	case "cloudflare":
		return regionCoords["cloudflare-global"].Lat, regionCoords["cloudflare-global"].Lon
	default:
		return 37.7749, -122.4194
	}
}
