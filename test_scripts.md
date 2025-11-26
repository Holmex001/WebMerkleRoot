# Web Merkle Root 计算器测试用例

## 1. 测试 /api/root 接口

### 测试场景1: 基本功能测试 (2个叶子节点)
```bash
# Windows PowerShell 格式
$jsonData = @{"leaves"=@("data1", "data2")} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/root" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl (需要单独安装)
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2"]}' http://localhost:8080/api/root
```

### 测试场景2: 最大叶子数测试 (8个叶子节点)
```bash
# Windows PowerShell 格式
$jsonData = @{"leaves"=@("data1", "data2", "data3", "data4", "data5", "data6", "data7", "data8")} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/root" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3","data4","data5","data6","data7","data8"]}' http://localhost:8080/api/root
```

### 测试场景3: 奇数叶子数测试 (3个叶子节点)
```bash
# Windows PowerShell 格式
$jsonData = @{"leaves"=@("data1", "data2", "data3")} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/root" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3"]}' http://localhost:8080/api/root
```

### 测试场景4: 错误输入测试 (少于2个叶子)
```bash
# Windows PowerShell 格式
$jsonData = @{"leaves"=@("data1")} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/root" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1"]}' http://localhost:8080/api/root
```

### 测试场景5: 错误输入测试 (多于8个叶子)
```bash
# Windows PowerShell 格式
$jsonData = @{"leaves"=@("data1", "data2", "data3", "data4", "data5", "data6", "data7", "data8", "data9")} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/root" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3","data4","data5","data6","data7","data8","data9"]}' http://localhost:8080/api/root
```

### 预期响应格式:
```json
{
  "root": "<64字符长的十六进制哈希>",
  "levels": [
    ["叶子节点1的哈希", "叶子节点2的哈希", ...],
    ["第一层合并后的哈希1", "第一层合并后的哈希2", ...],
    ...,
    ["根哈希"]
  ]
}

## 2. 测试 /api/proof 接口

### 测试场景1: 基本功能测试 (验证索引0的叶子节点)
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaves"=@("data1", "data2", "data3", "data4");
    "index"=0
} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/proof" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3","data4"],"index":0}' http://localhost:8080/api/proof
```

### 测试场景2: 验证中间索引的叶子节点
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaves"=@("data1", "data2", "data3", "data4");
    "index"=2
} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/proof" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3","data4"],"index":2}' http://localhost:8080/api/proof
```

### 测试场景3: 验证最后一个索引的叶子节点
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaves"=@("data1", "data2", "data3");
    "index"=2
} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/proof" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2","data3"],"index":2}' http://localhost:8080/api/proof
```

### 测试场景4: 错误输入测试 (索引超出范围)
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaves"=@("data1", "data2");
    "index"=5
} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/proof" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2"],"index":5}' http://localhost:8080/api/proof
```

### 测试场景5: 错误输入测试 (负索引)
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaves"=@("data1", "data2");
    "index"=-1
} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/api/proof" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaves":["data1","data2"],"index":-1}' http://localhost:8080/api/proof
```

### 预期响应格式:
```json
{
  "root": "<64字符长的十六进制哈希>",
  "leaf_hash": "<选中叶子节点的哈希>",
  "proof": [
    {"dir": "left", "hash": "<兄弟节点的哈希>"},
    {"dir": "right", "hash": "<兄弟节点的哈希>"}
  ]
}

## 3. 测试 /api/verify 接口

### 测试场景1: 成功验证测试 (使用真实数据)
```bash
# 首先运行proof接口获取证明数据，然后使用这些数据进行验证
# Windows PowerShell 格式 (假设已知正确的proof数据)
$jsonData = @{
    "leaf"="data1";
    "root"="<从proof接口获取的root值>";
    "proof"=@(
        @{"dir"="right"; "hash"="<兄弟节点哈希1>"},
        @{"dir"="right"; "hash"="<兄弟节点哈希2>"}
    )
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://localhost:8080/api/verify" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl (使用示例数据)
curl -X POST -H "Content-Type: application/json" -d '{"leaf":"data1","root":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","proof":[{"dir":"right","hash":"989763670b9a2f1c943b4546e61c5bf3ee5774376541a3a3c6120757f624e318"}]}' http://localhost:8080/api/verify
```

### 测试场景2: 错误的叶子数据测试
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaf"="wrong_data";
    "root"="<从proof接口获取的root值>";
    "proof"=@(
        @{"dir"="right"; "hash"="<兄弟节点哈希1>"},
        @{"dir"="right"; "hash"="<兄弟节点哈希2>"}
    )
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://localhost:8080/api/verify" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaf":"wrong_data","root":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","proof":[{"dir":"right","hash":"989763670b9a2f1c943b4546e61c5bf3ee5774376541a3a3c6120757f624e318"}]}' http://localhost:8080/api/verify
```

### 测试场景3: 错误的证明路径测试
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaf"="data1";
    "root"="<从proof接口获取的root值>";
    "proof"=@(
        @{"dir"="wrong_dir"; "hash"="<兄弟节点哈希>"}
    )
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://localhost:8080/api/verify" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaf":"data1","root":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","proof":[{"dir":"wrong_dir","hash":"989763670b9a2f1c943b4546e61c5bf3ee5774376541a3a3c6120757f624e318"}]}' http://localhost:8080/api/verify
```

### 测试场景4: 错误的根哈希测试
```bash
# Windows PowerShell 格式
$jsonData = @{
    "leaf"="data1";
    "root"="0000000000000000000000000000000000000000000000000000000000000000";
    "proof"=@(
        @{"dir"="right"; "hash"="<兄弟节点哈希>"}
    )
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://localhost:8080/api/verify" -Method Post -ContentType "application/json" -Body $jsonData

# 或使用curl
curl -X POST -H "Content-Type: application/json" -d '{"leaf":"data1","root":"0000000000000000000000000000000000000000000000000000000000000000","proof":[{"dir":"right","hash":"989763670b9a2f1c943b4546e61c5bf3ee5774376541a3a3c6120757f624e318"}]}' http://localhost:8080/api/verify
```

### 预期响应格式:
```json
{
  "valid": true  // 或 false
}
```