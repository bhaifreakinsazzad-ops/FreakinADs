package main

// =============================================================================
// FreakinADs — demo.go : sample data so the app runs before tokens are set
// =============================================================================

func demoLocations() []SubAccount {
	return []SubAccount{
		{ID: "loc-demo-1", Name: "Apex Dental Clinics"},
		{ID: "loc-demo-2", Name: "Summit Roofing Co."},
		{ID: "loc-demo-3", Name: "Bella Medi-Spa"},
		{ID: "loc-demo-4", Name: "IronGate Fitness"},
		{ID: "loc-demo-5", Name: "NovaLaw Injury Group"},
	}
}

func demoAdAccounts(loc string) []AdAccount {
	return []AdAccount{
		{ID: "act-g-9001", Name: "Apex Dental — Google Ads", Type: "google", Status: "CONNECTED", Balance: 1250.00, Currency: "USD", DailyBudget: 120, LifetimeSpent: 18422.55, OwnerLocation: "Apex Dental Clinics"},
		{ID: "act-fb-4402", Name: "Summit Roofing — Meta Ads", Type: "facebook", Status: "CONNECTED", Balance: 640.30, Currency: "USD", DailyBudget: 75, LifetimeSpent: 9811.20, OwnerLocation: "Summit Roofing Co."},
		{ID: "act-fb-4409", Name: "Bella Medi-Spa — Meta Ads", Type: "facebook", Status: "CONNECTED", Balance: 2210.00, Currency: "USD", DailyBudget: 200, LifetimeSpent: 27350.75, OwnerLocation: "Bella Medi-Spa"},
		{ID: "act-tt-7781", Name: "IronGate — TikTok Ads", Type: "tiktok", Status: "NEEDS_REAUTH", Balance: 0, Currency: "USD", DailyBudget: 50, LifetimeSpent: 3120.40, OwnerLocation: "IronGate Fitness"},
		{ID: "act-li-5510", Name: "NovaLaw — LinkedIn B2B", Type: "linkedin", Status: "CONNECTED", Balance: 1800.00, Currency: "USD", DailyBudget: 90, LifetimeSpent: 6420.15, OwnerLocation: "NovaLaw Injury Group"},
		{ID: "act-g-9010", Name: "NovaLaw — Google Search", Type: "google", Status: "CONNECTED", Balance: 5400.00, Currency: "USD", DailyBudget: 300, LifetimeSpent: 41208.90, OwnerLocation: "NovaLaw Injury Group"},
	}
}

func demoCampaigns(loc string) []Campaign {
	return filterByLocation(demoAllCampaigns(), loc)
}

// demoAllCampaigns is the full fake agency dataset.
func demoAllCampaigns() []Campaign {
	all := []Campaign{
		{ID: "cmp-1001", Name: "Emergency Dental — Search", AdAccountID: "act-g-9001", AdAccountName: "Apex Dental — Google Ads", Platform: "google", Status: "ACTIVE", Objective: "Leads", DailyBudget: 80, Spend: 4210.55, Impressions: 184000, Clicks: 3920, Leads: 214, Appointments: 96, PipelineValue: 58200, Roi: 13.8, StartDate: "2026-08-01", EndDate: "", Tags: []string{"dental", "search", "hot"}, LocationID: "loc-demo-1", LocationName: "Apex Dental Clinics"},
		{ID: "cmp-1002", Name: "Implants Promo — Display", AdAccountID: "act-g-9001", AdAccountName: "Apex Dental — Google Ads", Platform: "google", Status: "PAUSED", Objective: "Leads", DailyBudget: 40, Spend: 1120.10, Impressions: 96000, Clicks: 840, Leads: 31, Appointments: 9, PipelineValue: 12400, Roi: 11.1, StartDate: "2026-07-15", EndDate: "2026-09-30", Tags: []string{"dental", "display"}, LocationID: "loc-demo-1", LocationName: "Apex Dental Clinics"},
		{ID: "cmp-2001", Name: "Storm Damage Leads — Meta", AdAccountID: "act-fb-4402", AdAccountName: "Summit Roofing — Meta Ads", Platform: "facebook", Status: "ACTIVE", Objective: "Leads", DailyBudget: 75, Spend: 3311.20, Impressions: 412000, Clicks: 6100, Leads: 178, Appointments: 61, PipelineValue: 84500, Roi: 25.5, StartDate: "2026-09-01", Tags: []string{"roofing", "seasonal"}, LocationID: "loc-demo-2", LocationName: "Summit Roofing Co."},
		{ID: "cmp-3001", Name: "Botox Offer — IG Reels", AdAccountID: "act-fb-4409", AdAccountName: "Bella Medi-Spa — Meta Ads", Platform: "facebook", Status: "ACTIVE", Objective: "Bookings", DailyBudget: 150, Spend: 6720.75, Impressions: 890000, Clicks: 14200, Leads: 402, Appointments: 231, PipelineValue: 96300, Roi: 14.3, StartDate: "2026-08-20", Tags: []string{"medspa", "reels", "viral"}, LocationID: "loc-demo-3", LocationName: "Bella Medi-Spa"},
		{ID: "cmp-3002", Name: "Retargeting — Cart Abandon", AdAccountID: "act-fb-4409", AdAccountName: "Bella Medi-Spa — Meta Ads", Platform: "facebook", Status: "ACTIVE", Objective: "Purchase", DailyBudget: 50, Spend: 980.00, Impressions: 64000, Clicks: 2100, Leads: 58, Appointments: 0, PipelineValue: 7100, Roi: 7.2, StartDate: "2026-09-10", Tags: []string{"retarget"}, LocationID: "loc-demo-3", LocationName: "Bella Medi-Spa"},
		{ID: "cmp-4001", Name: "Gym Challenge — TikTok", AdAccountID: "act-tt-7781", AdAccountName: "IronGate — TikTok Ads", Platform: "tiktok", Status: "DRAFT", Objective: "Leads", DailyBudget: 50, Spend: 0, Impressions: 0, Clicks: 0, Leads: 0, Appointments: 0, PipelineValue: 0, Roi: 0, StartDate: "2026-10-25", Tags: []string{"fitness", "challenge"}, LocationID: "loc-demo-4", LocationName: "IronGate Fitness"},
		{ID: "cmp-6001", Name: "B2B Referral Partners — LinkedIn", AdAccountID: "act-li-5510", AdAccountName: "NovaLaw — LinkedIn B2B", Platform: "linkedin", Status: "ACTIVE", Objective: "Leads", DailyBudget: 90, Spend: 6420.15, Impressions: 42000, Clicks: 1180, Leads: 44, Appointments: 18, PipelineValue: 61000, Roi: 9.5, StartDate: "2026-09-05", Tags: []string{"b2b", "linkedin"}, LocationID: "loc-demo-5", LocationName: "NovaLaw Injury Group"},
		{ID: "cmp-5001", Name: "PI Search — Car Accidents", AdAccountID: "act-g-9010", AdAccountName: "NovaLaw — Google Search", Platform: "google", Status: "ACTIVE", Objective: "Leads", DailyBudget: 300, Spend: 12040.90, Impressions: 98000, Clicks: 4410, Leads: 132, Appointments: 74, PipelineValue: 342000, Roi: 28.4, StartDate: "2026-06-01", Tags: []string{"legal", "pii", "high-value"}, LocationID: "loc-demo-5", LocationName: "NovaLaw Injury Group"},
		{ID: "cmp-5002", Name: "Brand — YouTube Bumpers", AdAccountID: "act-g-9010", AdAccountName: "NovaLaw — Google Search", Platform: "google", Status: "COMPLETED", Objective: "Awareness", DailyBudget: 60, Spend: 2160.00, Impressions: 1250000, Clicks: 3100, Leads: 12, Appointments: 3, PipelineValue: 9000, Roi: 4.2, StartDate: "2026-05-01", EndDate: "2026-07-31", Tags: []string{"brand", "video"}, LocationID: "loc-demo-5", LocationName: "NovaLaw Injury Group"},
	}

	return all
}

// filterByLocation keeps only campaigns of one client sub-account (empty = all).
func filterByLocation(list []Campaign, locID string) []Campaign {
	if locID == "" {
		return list
	}
	out := make([]Campaign, 0, len(list))
	for _, c := range list {
		if c.LocationID == locID {
			out = append(out, c)
		}
	}
	return out
}

func demoAdGroups(campaignID string) []AdGroup {
	base := []AdGroup{
		{ID: "ag-1", CampaignID: campaignID, Name: "High Intent Keywords", Status: "ACTIVE", Targeting: "Search terms: dentist near me, emergency tooth pain", BudgetShare: 60, Spend: 2526.33, Results: 128},
		{ID: "ag-2", CampaignID: campaignID, Name: "Broad Match + AI Max", Status: "ACTIVE", Targeting: "Broad, radius 25mi, ages 25-65", BudgetShare: 25, Spend: 1052.64, Results: 54},
		{ID: "ag-3", CampaignID: campaignID, Name: "Remarketing List", Status: "PAUSED", Targeting: "Website visitors last 30 days", BudgetShare: 15, Spend: 631.58, Results: 32},
	}
	return base
}

func demoSnapshots(loc string) []map[string]any {
	return []map[string]any{
		{"id": "snap-1", "name": "Q3 ROAS Snapshot", "createdAt": "2026-10-01T09:00:00Z", "campaignId": "cmp-1001", "spend": 4210.55, "leads": 214, "pipelineValue": 58200, "roi": 13.8},
		{"id": "snap-2", "name": "Storm Season Report", "createdAt": "2026-09-30T18:20:00Z", "campaignId": "cmp-2001", "spend": 3311.20, "leads": 178, "pipelineValue": 84500, "roi": 25.5},
		{"id": "snap-3", "name": "Medi-Spa Monthly", "createdAt": "2026-09-30T17:05:00Z", "campaignId": "cmp-3001", "spend": 6720.75, "leads": 402, "pipelineValue": 96300, "roi": 14.3},
	}
}
