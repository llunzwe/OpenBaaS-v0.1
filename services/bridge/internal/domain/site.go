// Package domain provides site-awareness types for Bridge resilience.
//
// Bridge replicas are deployed across multiple physical sites in Zimbabwe
// (Rackspace/Zar, TelOne, and a third site). Site awareness enables
// per-site metrics, affinity-aware routing, and disaster recovery.
package domain

// SiteID identifies a physical deployment site.
type SiteID string

const (
	// SiteRackzar represents the Rackspace/Zar primary site (Harare).
	SiteRackzar SiteID = "rackzar"

	// SiteTelOne represents the TelOne secondary site (Harare/Bulawayo).
	SiteTelOne SiteID = "telone"

	// SiteThird represents the third disaster-recovery site.
	SiteThird SiteID = "third-site"
)

// IsValid returns true if the site ID is a known deployment site.
func (s SiteID) IsValid() bool {
	switch s {
	case SiteRackzar, SiteTelOne, SiteThird:
		return true
	}
	return false
}

// SiteInfo holds runtime information about a Bridge replica's site.
type SiteInfo struct {
	ID       SiteID
	Name     string
	Region   string
	Priority int // Lower = higher priority for primary routing
}

// AllSites returns the canonical list of deployment sites.
func AllSites() []SiteInfo {
	return []SiteInfo{
		{ID: SiteRackzar, Name: "Rackspace Zimbabwe", Region: "Harare", Priority: 1},
		{ID: SiteTelOne, Name: "TelOne Data Centre", Region: "Bulawayo", Priority: 2},
		{ID: SiteThird, Name: "Disaster Recovery Site", Region: "Mutare", Priority: 3},
	}
}
