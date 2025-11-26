# Web Merkle Root Calculator - Simple Test Script
# This script tests all three API endpoints: /api/root, /api/proof, /api/verify

# Test server URL
$BASE_URL = "http://localhost:8080"

# Display script information
Write-Host "
Web Merkle Root Calculator API Test Script"
Write-Host "==========================================="
Write-Host "Make sure the server is running at $BASE_URL"
Write-Host "This script will test three main API endpoints\n"

# Wait for user confirmation
Read-Host "Press Enter to start testing, or Ctrl+C to cancel..."

# Define test functions
function Test-RootAPI {
    Write-Host "
============================================="
    Write-Host "Testing /api/root endpoint"
    Write-Host "============================================="
    
    # Test scenario 1: 2 leaf nodes
    Write-Host "
Test scenario 1: 2 leaf nodes..."
    try {
        $leaves = @("data1", "data2")
        $body = @{ leaves = $leaves }
        $json = $body | ConvertTo-Json
        $response = Invoke-RestMethod -Uri "$BASE_URL/api/root" -Method Post -ContentType "application/json" -Body $json
        Write-Host "Success! Response: $($response | ConvertTo-Json)"
    } catch {
        Write-Host "Failed! Error: $($_.Exception.Message)"
    }
    
    # Test scenario 2: 4 leaf nodes
    Write-Host "
Test scenario 2: 4 leaf nodes..."
    try {
        $leaves = @("data1", "data2", "data3", "data4")
        $body = @{ leaves = $leaves }
        $json = $body | ConvertTo-Json
        $response = Invoke-RestMethod -Uri "$BASE_URL/api/root" -Method Post -ContentType "application/json" -Body $json
        Write-Host "Success! Response: $($response | ConvertTo-Json)"
    } catch {
        Write-Host "Failed! Error: $($_.Exception.Message)"
    }
}

function Test-ProofAPI {
    Write-Host "
============================================="
    Write-Host "Testing /api/proof endpoint"
    Write-Host "============================================="
    
    # Test scenario 1: Leaf node at index 0
    Write-Host "
Test scenario 1: Leaf node at index 0..."
    try {
        $leaves = @("data1", "data2", "data3", "data4")
        $body = @{ leaves = $leaves; index = 0 }
        $json = $body | ConvertTo-Json
        $response = Invoke-RestMethod -Uri "$BASE_URL/api/proof" -Method Post -ContentType "application/json" -Body $json
        Write-Host "Success! Response: $($response | ConvertTo-Json)"
        return $response
    } catch {
        Write-Host "Failed! Error: $($_.Exception.Message)"
        return $null
    }
}

function Test-VerifyAPI($proofResponse) {
    if ($proofResponse -eq $null) {
        Write-Host "
Cannot test /api/verify endpoint because /api/proof test failed"
        return
    }
    
    Write-Host "
============================================="
    Write-Host "Testing /api/verify endpoint"
    Write-Host "============================================="
    
    # Test scenario 1: Successful verification
    Write-Host "
Test scenario 1: Successful verification..."
    try {
        $body = @{ 
            leaf = "data1"
            root = $proofResponse.root
            proof = $proofResponse.proof
        }
        $json = $body | ConvertTo-Json -Depth 3
        $response = Invoke-RestMethod -Uri "$BASE_URL/api/verify" -Method Post -ContentType "application/json" -Body $json
        Write-Host "Success! Response: $($response | ConvertTo-Json)"
    } catch {
        Write-Host "Failed! Error: $($_.Exception.Message)"
    }
}

function Test-Integration {
    Write-Host "
============================================="
    Write-Host "Integration Test"
    Write-Host "============================================="
    
    try {
        # 1. Calculate Merkle Root
        Write-Host "
1. Calculate Merkle Root..."
        $leaves = @("test1", "test2", "test3", "test4")
        $rootBody = @{ leaves = $leaves }
        $rootJson = $rootBody | ConvertTo-Json
        $rootResponse = Invoke-RestMethod -Uri "$BASE_URL/api/root" -Method Post -ContentType "application/json" -Body $rootJson
        Write-Host "Root: $($rootResponse.root)"
        
        # 2. Generate proof
        Write-Host "
2. Generate proof..."
        $proofBody = @{ leaves = $leaves; index = 1 }
        $proofJson = $proofBody | ConvertTo-Json
        $proofResponse = Invoke-RestMethod -Uri "$BASE_URL/api/proof" -Method Post -ContentType "application/json" -Body $proofJson
        
        # 3. Verify proof
        Write-Host "
3. Verify proof..."
        $verifyBody = @{ 
            leaf = $leaves[1]
            root = $proofResponse.root
            proof = $proofResponse.proof
        }
        $verifyJson = $verifyBody | ConvertTo-Json -Depth 3
        $verifyResponse = Invoke-RestMethod -Uri "$BASE_URL/api/verify" -Method Post -ContentType "application/json" -Body $verifyJson
        
        if ($verifyResponse.valid -eq $true) {
            Write-Host "Integration test successful! Verification result: $($verifyResponse.valid)"
        } else {
            Write-Host "Integration test failed! Verification result: $($verifyResponse.valid)"
        }
    } catch {
        Write-Host "Integration test failed! Error: $($_.Exception.Message)"
    }
}

# Run all tests
Test-RootAPI
$proofResponse = Test-ProofAPI
Test-VerifyAPI $proofResponse
Test-Integration

Write-Host "
Testing completed!"