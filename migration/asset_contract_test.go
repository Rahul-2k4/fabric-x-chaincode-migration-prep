package migration

import "testing"

func TestAssetContractUsesPortableStateOperations(t *testing.T) {
	store := NewMemoryState()
	contract := NewAssetContract(store)

	if err := contract.CreateAsset("asset1", "blue", 5, "Rahul", 300); err != nil {
		t.Fatalf("CreateAsset() error = %v", err)
	}

	asset, err := contract.ReadAsset("asset1")
	if err != nil {
		t.Fatalf("ReadAsset() error = %v", err)
	}

	if asset.ID != "asset1" || asset.Color != "blue" || asset.Size != 5 || asset.Owner != "Rahul" || asset.AppraisedValue != 300 {
		t.Fatalf("unexpected asset: %#v", asset)
	}
}

func TestAssetContractRejectsDuplicateAsset(t *testing.T) {
	store := NewMemoryState()
	contract := NewAssetContract(store)

	if err := contract.CreateAsset("asset1", "blue", 5, "Rahul", 300); err != nil {
		t.Fatalf("CreateAsset() first error = %v", err)
	}

	if err := contract.CreateAsset("asset1", "red", 7, "LFDT", 500); err == nil {
		t.Fatal("CreateAsset() duplicate error = nil, want error")
	}
}

func TestClassicShimAdapterCanRunPortableContractLogic(t *testing.T) {
	stub := NewClassicShimStub()
	adapter := NewClassicShimAdapter(stub)
	contract := NewAssetContract(adapter.State())

	if err := contract.CreateAsset("asset1", "blue", 5, "Rahul", 300); err != nil {
		t.Fatalf("CreateAsset() error = %v", err)
	}

	if got := stub.Writes()["asset1"]; got == "" {
		t.Fatal("classic stub received no write for asset1")
	}
}

func TestFabricXProposalAdapterCanCollectReadWriteSet(t *testing.T) {
	adapter := NewFabricXProposalAdapter()
	contract := NewAssetContract(adapter.State())

	if err := contract.CreateAsset("asset1", "blue", 5, "Rahul", 300); err != nil {
		t.Fatalf("CreateAsset() error = %v", err)
	}

	rwset := adapter.ReadWriteSet()
	if len(rwset.Writes) != 1 {
		t.Fatalf("len(rwset.Writes) = %d, want 1", len(rwset.Writes))
	}
	if rwset.Writes[0].Key != "asset1" {
		t.Fatalf("write key = %q, want asset1", rwset.Writes[0].Key)
	}
}
