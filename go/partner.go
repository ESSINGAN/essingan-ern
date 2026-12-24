package ern

// The ERI prefixes of the partner programme's resources (ADR-0086 D9, proposed,
// with the engineering review's order proposal). Each is free in the corpus and
// in the Hub API contract, and fits the contract's prefix rule ^[a-z]{1,4}$.
const (
	// PrefixPartnerProfile: ern:<partition>:partner::<partner-acct>:profile/pp-… (E2).
	PrefixPartnerProfile = "pp"
	// PrefixPartnerLink: ern:<partition>:partner::<customer-acct>:link/pl-… (E2),
	// owned by the customer account.
	PrefixPartnerLink = "pl"
	// PrefixChannelLink: ern:<partition>:partner::<reseller-acct>:channel-link/cl-… (E2),
	// a master and a reseller, owned by the reseller account.
	PrefixChannelLink = "cl"
	// PrefixDealRegistration: ern:<partition>:partner::<partner-acct>:deal/dl-… (E2).
	PrefixDealRegistration = "dl"
	// PrefixResalePriceList: ern:<partition>:partner::<partner-acct>:price-list/prl-… (E2).
	// The wholesale price list is ESSINGAN-managed: ern:<partition>:partner:::price-list/<name> (E9).
	PrefixResalePriceList = "prl"
	// PrefixStatement: ern:<partition>:billing::<partner-acct>:statement/stm-… (E2).
	PrefixStatement = "stm"
	// PrefixPayout: ern:<partition>:billing::<partner-acct>:payout/po-… (E2).
	PrefixPayout = "po"
	// PrefixOrderProposal: ern:<partition>:scu::<customer-acct>:order-proposal/opr-… (E2).
	// An order proposal is its own SCU resource, not an SCU order: the order is
	// created from it when the customer approves it.
	PrefixOrderProposal = "opr"
	// PrefixProgramChange: ern:<partition>:partnerprogram::<back-office-acct>:change/chg-… (E2),
	// a change of the partner programme waiting for a second administrator.
	PrefixProgramChange = "chg"
)

// PartnerPrefixes returns the ERI prefixes of the partner programme, in the
// order of the constants above.
func PartnerPrefixes() []string {
	return []string{
		PrefixPartnerProfile, PrefixPartnerLink, PrefixChannelLink, PrefixDealRegistration,
		PrefixResalePriceList, PrefixStatement, PrefixPayout, PrefixOrderProposal, PrefixProgramChange,
	}
}
