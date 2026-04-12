// set-trustline — one-shot utility to establish a USDC trustline on the
// operator treasury. Must be run ONCE after generating a fresh treasury
// wallet, before the treasury can receive x402 USDC payments.
//
// Reads the secret key from X402_TREASURY_SECRET and the USDC classic
// issuer from X402_USDC_ISSUER (or defaults to Circle mainnet).
//
// Usage:
//   cd backend
//   go run ./cmd/set-trustline
//
// Idempotent: if the trustline already exists, Stellar returns
// op_already_exists and we exit 0 with a friendly message.
package main

import (
	"fmt"
	"os"

	"github.com/stellar/go/clients/horizonclient"
	"github.com/stellar/go/keypair"
	"github.com/stellar/go/network"
	"github.com/stellar/go/txnbuild"
)

func main() {
	secret := os.Getenv("X402_TREASURY_SECRET")
	if secret == "" {
		fmt.Fprintln(os.Stderr, "error: X402_TREASURY_SECRET not set")
		os.Exit(1)
	}

	issuer := os.Getenv("X402_USDC_ISSUER")
	if issuer == "" {
		// Circle mainnet USDC issuer
		issuer = "GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN"
	}

	netPassphrase := network.PublicNetworkPassphrase
	if os.Getenv("X402_NETWORK") == "stellar:testnet" {
		netPassphrase = network.TestNetworkPassphrase
	}

	kp, err := keypair.ParseFull(secret)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid secret key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Treasury: %s\n", kp.Address())
	fmt.Printf("Network:  %s\n", netPassphrase)
	fmt.Printf("Asset:    USDC issued by %s\n", issuer)
	fmt.Println()

	var client *horizonclient.Client
	if netPassphrase == network.PublicNetworkPassphrase {
		client = horizonclient.DefaultPublicNetClient
	} else {
		client = horizonclient.DefaultTestNetClient
	}

	// Load the source account
	acc, err := client.AccountDetail(horizonclient.AccountRequest{AccountID: kp.Address()})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to load treasury account: %v\n", err)
		os.Exit(1)
	}

	// Check if the trustline already exists
	for _, b := range acc.Balances {
		if b.Asset.Type == "credit_alphanum4" && b.Asset.Code == "USDC" && b.Asset.Issuer == issuer {
			fmt.Printf("✓ USDC trustline already exists (balance: %s)\n", b.Balance)
			return
		}
	}

	// Build the ChangeTrust transaction
	usdcAsset := txnbuild.CreditAsset{Code: "USDC", Issuer: issuer}
	changeTrustAsset, err := usdcAsset.ToChangeTrustAsset()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: asset conversion: %v\n", err)
		os.Exit(1)
	}

	op := &txnbuild.ChangeTrust{
		Line: changeTrustAsset,
		// Default limit (unlimited)
	}

	tx, err := txnbuild.NewTransaction(txnbuild.TransactionParams{
		SourceAccount:        &acc,
		IncrementSequenceNum: true,
		Operations:           []txnbuild.Operation{op},
		BaseFee:              txnbuild.MinBaseFee * 10,
		Preconditions: txnbuild.Preconditions{
			TimeBounds: txnbuild.NewTimeout(120),
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: build tx: %v\n", err)
		os.Exit(1)
	}

	signed, err := tx.Sign(netPassphrase, kp)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: sign tx: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Submitting ChangeTrust to Horizon...")
	resp, err := client.SubmitTransaction(signed)
	if err != nil {
		// Check if it's "already exists" — idempotency
		if hErr, ok := err.(*horizonclient.Error); ok {
			if codes, codeErr := hErr.ResultCodes(); codeErr == nil {
				for _, opCode := range codes.OperationCodes {
					if opCode == "op_already_exists" {
						fmt.Println("✓ Trustline already exists (idempotent success)")
						return
					}
				}
			}
		}
		fmt.Fprintf(os.Stderr, "error: submit tx: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Trustline established. tx: %s\n", resp.Hash)
	fmt.Printf("  https://stellar.expert/explorer/public/tx/%s\n", resp.Hash)
}
