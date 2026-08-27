Merchant User Service & KYC Verification Spec
The user-service manages merchant onboarding, profile registrations, and automated tax ID KYC document verification.
Documentation & Engineering Contributors
Technical architecture specifications authored by Pooja Bhatia (E17). Core implementation and KYC verification logic developed by Keyuri Sheth (E02) and Ananya Sharma (E07).
services/user/merchant_profile.go: Merchant profile model and onboarding parameters.
services/user/kyc_verifier.go: Tax ID KYC validation worker.
