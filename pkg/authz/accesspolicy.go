// Package authz provides access policy checking for role-based time/IP/region restrictions.
package authz

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// PolicyMode defines the restriction mode for IP/Region policies.
const (
	PolicyModeUnrestricted = 0 // No restriction
	PolicyModeWhitelist    = 1 // Only listed entries are allowed
	PolicyModeBlacklist    = 2 // Listed entries are blocked
)

// AccessPolicy is the top-level access policy for a role.
// It combines time, IP, and region restrictions.
// All sub-policies are optional (nil = unrestricted for that dimension).
type AccessPolicy struct {
	Time   *TimePolicy   `json:"time,omitempty"`
	IP     *IPPolicy     `json:"ip,omitempty"`
	Region *RegionPolicy `json:"region,omitempty"`
}

// IsEmpty returns true if no restrictions are configured.
func (p *AccessPolicy) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.Time.IsEmpty() && p.IP.IsEmpty() && p.Region.IsEmpty()
}

// TimePolicy defines time-based access restrictions.
type TimePolicy struct {
	ValidFrom      *time.Time   `json:"valid_from,omitempty"`
	ValidUntil     *time.Time   `json:"valid_until,omitempty"`
	WeeklySchedule []WeeklySlot `json:"weekly_schedule,omitempty"`
}

// IsEmpty returns true if no time restrictions are configured.
func (p *TimePolicy) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.ValidFrom == nil && p.ValidUntil == nil && len(p.WeeklySchedule) == 0
}

// WeeklySlot defines a recurring time window on a specific day of week.
// DayOfWeek: 1=Monday ... 7=Sunday (ISO 8601).
// StartTime/EndTime format: "HH:MM" (24-hour, local timezone).
type WeeklySlot struct {
	DayOfWeek int32  `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// IPPolicy defines IP-based access restrictions using CIDR notation.
type IPPolicy struct {
	Mode  int32    `json:"mode"`
	CIDRs []string `json:"cidrs,omitempty"`
}

// IsEmpty returns true if no IP restrictions are configured.
func (p *IPPolicy) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.Mode == PolicyModeUnrestricted || len(p.CIDRs) == 0
}

// RegionPolicy defines geography-based access restrictions using ISO country codes.
type RegionPolicy struct {
	Mode         int32    `json:"mode"`
	CountryCodes []string `json:"country_codes,omitempty"`
}

// IsEmpty returns true if no region restrictions are configured.
func (p *RegionPolicy) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.Mode == PolicyModeUnrestricted || len(p.CountryCodes) == 0
}

// CheckTime evaluates whether the given time satisfies the time policy.
// Returns true if the policy is empty or the time is within the allowed window.
func (p *TimePolicy) CheckTime(now time.Time) bool {
	if p.IsEmpty() {
		return true
	}

	// Check valid_from
	if p.ValidFrom != nil && now.Before(*p.ValidFrom) {
		return false
	}

	// Check valid_until
	if p.ValidUntil != nil && now.After(*p.ValidUntil) {
		return false
	}

	// Check weekly schedule
	if len(p.WeeklySchedule) > 0 {
		if !matchWeeklySchedule(p.WeeklySchedule, now) {
			return false
		}
	}

	return true
}

// matchWeeklySchedule checks if the current time falls within any configured weekly slot.
func matchWeeklySchedule(slots []WeeklySlot, now time.Time) bool {
	// ISO weekday: Monday=1 ... Sunday=7
	weekday := int32(now.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday: Go's Weekday() returns 0, convert to ISO 7
	}

	currentTime := now.Format("15:04")

	for _, slot := range slots {
		if slot.DayOfWeek != weekday {
			continue
		}
		if currentTime >= slot.StartTime && currentTime <= slot.EndTime {
			return true
		}
	}

	return false
}

// CheckIP evaluates whether the given IP address satisfies the IP policy.
// Returns true if the policy is empty or the IP is allowed. A configured IP
// restriction without a client IP fails closed.
func (p *IPPolicy) CheckIP(ip string) bool {
	if p.IsEmpty() {
		return true
	}
	if ip == "" {
		return false
	}

	matched := isIPInCIDRList(ip, p.CIDRs)

	switch p.Mode {
	case PolicyModeWhitelist:
		return matched
	case PolicyModeBlacklist:
		return !matched
	default:
		return false
	}
}

// isIPInCIDRList checks if the IP matches any CIDR in the list.
func isIPInCIDRList(ip string, cidrs []string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}

	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(parsedIP) {
			return true
		}
	}

	return false
}

// CheckRegion evaluates whether the given country code satisfies the region policy.
// Returns true if the policy is empty or the country is allowed.
func (p *RegionPolicy) CheckRegion(countryCode string) bool {
	if p.IsEmpty() {
		return true
	}

	matched := false
	for _, code := range p.CountryCodes {
		if strings.EqualFold(code, countryCode) {
			matched = true
			break
		}
	}

	switch p.Mode {
	case PolicyModeWhitelist:
		return matched
	case PolicyModeBlacklist:
		return !matched
	default:
		return false
	}
}

// Validate checks the policy for structural correctness.
func (p *AccessPolicy) Validate() error {
	if p == nil {
		return nil
	}

	// Validate time policy
	if p.Time != nil {
		if p.Time.ValidFrom != nil && p.Time.ValidUntil != nil {
			if p.Time.ValidFrom.After(*p.Time.ValidUntil) {
				return fmt.Errorf("valid_from must be before valid_until")
			}
		}
		for i, slot := range p.Time.WeeklySchedule {
			if slot.DayOfWeek < 1 || slot.DayOfWeek > 7 {
				return fmt.Errorf("weekly slot %d: day_of_week must be 1-7", i)
			}
			if _, err := time.Parse("15:04", slot.StartTime); err != nil {
				return fmt.Errorf("weekly slot %d: invalid start_time format (expected HH:MM)", i)
			}
			if _, err := time.Parse("15:04", slot.EndTime); err != nil {
				return fmt.Errorf("weekly slot %d: invalid end_time format (expected HH:MM)", i)
			}
		}
	}

	// Validate IP policy
	if p.IP != nil && p.IP.Mode != PolicyModeUnrestricted {
		if p.IP.Mode != PolicyModeWhitelist && p.IP.Mode != PolicyModeBlacklist {
			return fmt.Errorf("ip policy mode must be 0, 1 or 2")
		}
		if len(p.IP.CIDRs) == 0 {
			return fmt.Errorf("restricted ip policy requires at least one CIDR")
		}
		for i, cidr := range p.IP.CIDRs {
			if _, _, err := net.ParseCIDR(cidr); err != nil {
				return fmt.Errorf("ip cidr %d: invalid CIDR format %q", i, cidr)
			}
		}
	}

	// Validate region policy
	if p.Region != nil && p.Region.Mode != PolicyModeUnrestricted {
		if p.Region.Mode != PolicyModeWhitelist && p.Region.Mode != PolicyModeBlacklist {
			return fmt.Errorf("region policy mode must be 0, 1 or 2")
		}
		if len(p.Region.CountryCodes) == 0 {
			return fmt.Errorf("restricted region policy requires at least one country code")
		}
		for i, code := range p.Region.CountryCodes {
			if len(code) != 2 {
				return fmt.Errorf("region country_code %d: must be 2-letter ISO code, got %q", i, code)
			}
		}
	}

	return nil
}
