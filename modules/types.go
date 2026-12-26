package modules

// DomainResult holds every finding gathered while scanning a domain.
type DomainResult struct {
	Domain string `json:"domain"`

	DNSRecords []string `json:"dns_records,omitempty"`
	DNSError   string   `json:"dns_error,omitempty"`

	MXRecords  []string `json:"mx_records,omitempty"`
	NSRecords  []string `json:"ns_records,omitempty"`
	TXTRecords []string `json:"txt_records,omitempty"`
	CNAME      string   `json:"cname,omitempty"`

	SPFRecord   string `json:"spf_record,omitempty"`
	DMARCRecord string `json:"dmarc_record,omitempty"`

	TLSIssuer string   `json:"tls_issuer,omitempty"`
	TLSExpiry string   `json:"tls_expiry,omitempty"`
	TLSSANs   []string `json:"tls_sans,omitempty"`
	TLSError  string   `json:"tls_error,omitempty"`

	CTSubdomains []string `json:"ct_subdomains,omitempty"`
	CTError      string   `json:"ct_error,omitempty"`

	SecurityGrade   string   `json:"security_grade,omitempty"`
	MissingHeaders  []string `json:"missing_headers,omitempty"`
	SecHeadersError string   `json:"security_headers_error,omitempty"`

	WaybackFirst string `json:"wayback_first,omitempty"`
	WaybackLast  string `json:"wayback_last,omitempty"`
	WaybackError string `json:"wayback_error,omitempty"`

	GeoIPs     []GeoIPInfo `json:"geoip,omitempty"`
	GeoIPError string      `json:"geoip_error,omitempty"`

	WHOIS      string `json:"whois,omitempty"`
	WHOISError string `json:"whois_error,omitempty"`

	ReverseDNS []string `json:"reverse_dns,omitempty"`
	ReverseErr string   `json:"reverse_dns_error,omitempty"`

	Subdomains []SubdomainCheck `json:"subdomains,omitempty"`

	OpenPorts     []int  `json:"open_ports,omitempty"`
	PortScanError string `json:"port_scan_error,omitempty"`

	Emails        []string `json:"emails,omitempty"`
	PhoneNumbers  []string `json:"phone_numbers,omitempty"`
	CryptoWallets []string `json:"crypto_wallets,omitempty"`
	SocialLinks   []string `json:"social_links,omitempty"`

	Headers map[string][]string `json:"headers,omitempty"`
	FPError string              `json:"headers_error,omitempty"`
}

// GeoIPInfo is the geolocation of one resolved IP address.
type GeoIPInfo struct {
	IP      string `json:"ip"`
	Country string `json:"country,omitempty"`
	City    string `json:"city,omitempty"`
	ISP     string `json:"isp,omitempty"`
}

// SubdomainCheck is the outcome of probing a single candidate subdomain.
type SubdomainCheck struct {
	Name  string `json:"name"`
	Found bool   `json:"found"`
}

// UsernameResult holds every finding gathered while checking a username.
type UsernameResult struct {
	Username  string          `json:"username"`
	Platforms []PlatformCheck `json:"platforms,omitempty"`

	Variations       []string         `json:"variations,omitempty"`
	VariationMatches []VariationMatch `json:"variation_matches,omitempty"`
}

// VariationMatch is a hit found while checking a generated variation of the
// original username (e.g. "johndoe1") against a platform.
type VariationMatch struct {
	Username string `json:"username"`
	Platform string `json:"platform"`
	URL      string `json:"url,omitempty"`
}

// PlatformCheck is the outcome of checking a username on one platform.
type PlatformCheck struct {
	Platform string `json:"platform"`
	URL      string `json:"url,omitempty"`
	Found    bool   `json:"found"`
	Error    string `json:"error,omitempty"`
	// Unverifiable is true for platforms that can't be checked without an
	// account or a browser (e.g. X); Found is then always false and URL is
	// the profile to open by hand.
	Unverifiable bool `json:"unverifiable,omitempty"`
}
