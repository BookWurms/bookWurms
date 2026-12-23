// Contact data for the legal pages (imprint, privacy policy, terms).
// Every page in (legal) gets this as data.legal.
// Placeholders on purpose: real names and addresses are not committed to git.

export function load() {
	return {
		legal: {
			organisation: "bookWurms",
			representatives: "[Names of the team members]",
			street: "[Street and house number]",
			city: "[Postcode and city]",
			country: "Germany",
			email: "[contact@example.com]",
			lastUpdated: "9 December 2026"
		}
	};
}
