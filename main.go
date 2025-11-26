package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

// Merkle树节点
type MerkleNode struct {
	Hash []byte
}

// API请求和响应结构
type RootRequest struct {
	Leaves []string `json:"leaves"`
}

type RootResponse struct {
	Root   string     `json:"root"`
	Levels [][]string `json:"levels"`
}

type ProofRequest struct {
	Leaves []string `json:"leaves"`
	Index  int      `json:"index"`
}

type ProofResponse struct {
	Root      string     `json:"root"`
	LeafHash  string     `json:"leaf_hash"`
	Proof     []ProofItem `json:"proof"`
}

type ProofItem struct {
	Dir  string `json:"dir"`
	Hash string `json:"hash"`
}

type VerifyRequest struct {
	Leaf string     `json:"leaf"`
	Root string     `json:"root"`
	Proof []ProofItem `json:"proof"`
}

type VerifyResponse struct {
	Valid bool `json:"valid"`
}

// 计算单个字符串的SHA256哈希
func calculateHash(data string) []byte {
	hasher := sha256.New()
	hasher.Write([]byte(data))
	return hasher.Sum(nil)
}

// 合并两个哈希
func mergeHashes(left, right []byte) []byte {
	merged := append(left, right...)
	hasher := sha256.New()
	hasher.Write(merged)
	return hasher.Sum(nil)
}

// 计算Merkle根和所有层级
func calculateMerkleRoot(leaves []string) (string, [][]string) {
	// 计算叶子节点哈希
	var currentLevel [][]byte
	for _, leaf := range leaves {
		hash := calculateHash(leaf)
		currentLevel = append(currentLevel, hash)
	}

	// 存储所有层级
	var levels [][]string
	// 添加叶子层
	leafLevel := make([]string, len(currentLevel))
	for i, hash := range currentLevel {
		leafLevel[i] = hex.EncodeToString(hash)
	}
	levels = append(levels, leafLevel)

	// 构建Merkle树
	for len(currentLevel) > 1 {
		var nextLevel [][]byte

		// 两两合并哈希
		for i := 0; i < len(currentLevel); i += 2 {
			// 处理奇数情况：复制最后一个节点
			if i+1 >= len(currentLevel) {
				nextLevel = append(nextLevel, mergeHashes(currentLevel[i], currentLevel[i]))
			} else {
				nextLevel = append(nextLevel, mergeHashes(currentLevel[i], currentLevel[i+1]))
			}
		}

		// 添加当前层到levels
		levelStrs := make([]string, len(nextLevel))
		for i, hash := range nextLevel {
			levelStrs[i] = hex.EncodeToString(hash)
		}
		levels = append(levels, levelStrs)

		currentLevel = nextLevel
	}

	// 返回根哈希和所有层级
	root := hex.EncodeToString(currentLevel[0])
	return root, levels
}

// 生成Merkle证明
func generateMerkleProof(leaves []string, index int) (string, string, []ProofItem) {
	// 计算叶子节点哈希
	var currentLevel [][]byte
	for _, leaf := range leaves {
		hash := calculateHash(leaf)
		currentLevel = append(currentLevel, hash)
	}

	leafHash := hex.EncodeToString(currentLevel[index])
	proof := []ProofItem{}

	// 构建证明链
	for len(currentLevel) > 1 {
		var nextLevel [][]byte

		for i := 0; i < len(currentLevel); i += 2 {
			if i+1 >= len(currentLevel) {
				// 奇数情况，复制最后一个节点
				nextLevel = append(nextLevel, mergeHashes(currentLevel[i], currentLevel[i]))
				// 如果当前索引是最后一个节点
				if i == index {
					proof = append(proof, ProofItem{Dir: "right", Hash: hex.EncodeToString(currentLevel[i])})
					index = i / 2
				}
			} else {
				// 偶数情况
				nextLevel = append(nextLevel, mergeHashes(currentLevel[i], currentLevel[i+1]))
				// 检查当前索引是否在这对节点中
				if i == index {
					proof = append(proof, ProofItem{Dir: "right", Hash: hex.EncodeToString(currentLevel[i+1])})
					index = i / 2
				} else if i+1 == index {
					proof = append(proof, ProofItem{Dir: "left", Hash: hex.EncodeToString(currentLevel[i])})
					index = i / 2
				}
			}
		}

		currentLevel = nextLevel
	}

	root := hex.EncodeToString(currentLevel[0])
	return root, leafHash, proof
}

// 验证Merkle证明
func verifyMerkleProof(leaf string, root string, proof []ProofItem) bool {
	currentHash := calculateHash(leaf)

	for _, item := range proof {
		siblingHash, _ := hex.DecodeString(item.Hash)
		if item.Dir == "left" {
			// 兄弟在左侧：sha256(sibling || current)
			currentHash = mergeHashes(siblingHash, currentHash)
		} else {
			// 兄弟在右侧：sha256(current || sibling)
			currentHash = mergeHashes(currentHash, siblingHash)
		}
	}

	return hex.EncodeToString(currentHash) == root
}

// 处理API请求：计算根
func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RootRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// 验证输入
	if len(req.Leaves) < 2 || len(req.Leaves) > 8 {
		http.Error(w, "Leaves count must be between 2 and 8", http.StatusBadRequest)
		return
	}

	// 检查输入大小
	for _, leaf := range req.Leaves {
		if len(leaf) > 1024 {
			http.Error(w, "Each leaf must be less than 1KB", http.StatusBadRequest)
			return
		}
	}

	// 计算Merkle根和层级
	root, levels := calculateMerkleRoot(req.Leaves)

	// 返回响应
	resp := RootResponse{
		Root:   root,
		Levels: levels,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// 处理API请求：生成证明
func handleProof(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ProofRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// 验证输入
	if len(req.Leaves) < 2 || len(req.Leaves) > 8 {
		http.Error(w, "Leaves count must be between 2 and 8", http.StatusBadRequest)
		return
	}

	if req.Index < 0 || req.Index >= len(req.Leaves) {
		http.Error(w, "Index out of range", http.StatusBadRequest)
		return
	}

	// 生成证明
	root, leafHash, proof := generateMerkleProof(req.Leaves, req.Index)

	// 返回响应
	resp := ProofResponse{
		Root:     root,
		LeafHash: leafHash,
		Proof:    proof,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// 处理API请求：验证证明
func handleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// 验证证明
	valid := verifyMerkleProof(req.Leaf, req.Root, req.Proof)

	// 返回响应
	resp := VerifyResponse{
		Valid: valid,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// 提供前端页面
func handleIndex(w http.ResponseWriter, r *http.Request) {
	// 使用JS标签来避免Go模板引擎解析JavaScript中的${}语法
	tmplContent := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>Merkle Root 计算器</title>
	<style>
		* {
			margin: 0;
			padding: 0;
			box-sizing: border-box;
		}

		body {
			font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Arial, sans-serif;
			line-height: 1.6;
			color: #333;
			background-color: #f5f5f5;
			padding: 20px;
		}

		.container {
			max-width: 1200px;
			margin: 0 auto;
			background: white;
			border-radius: 8px;
			box-shadow: 0 2px 8px rgba(0,0,0,0.1);
			padding: 30px;
		}

		h1 {
			text-align: center;
			color: #1a1a1a;
			margin-bottom: 30px;
			font-size: 28px;
		}

		.main-content {
			display: flex;
			gap: 30px;
			margin-bottom: 30px;
		}

		.input-section,
		.output-section {
			flex: 1;
			background: #f9f9f9;
			border-radius: 6px;
			padding: 20px;
		}

		h2 {
			color: #1a1a1a;
			margin-bottom: 15px;
			font-size: 20px;
			font-weight: 500;
		}

		textarea {
			width: 100%;
			height: 200px;
			padding: 12px;
			border: 1px solid #ddd;
			border-radius: 4px;
			font-family: inherit;
			font-size: 14px;
			resize: vertical;
			margin-bottom: 15px;
		}

		textarea:focus {
			outline: none;
			border-color: #4285f4;
			box-shadow: 0 0 0 2px rgba(66, 133, 244, 0.2);
		}

		button {
			background-color: #4285f4;
			color: white;
			border: none;
			padding: 10px 20px;
			border-radius: 4px;
			font-size: 14px;
			cursor: pointer;
			transition: background-color 0.2s;
			margin-right: 10px;
			margin-bottom: 10px;
		}

		button:hover {
			background-color: #3367d6;
		}

		button:active {
			background-color: #2955b6;
		}

		#output {
			font-family: 'Courier New', monospace;
			font-size: 13px;
			background: #f1f1f1;
			padding: 15px;
			border-radius: 4px;
			max-height: 400px;
			overflow-y: auto;
			white-space: pre-wrap;
			word-break: break-all;
		}

		.level {
			margin-bottom: 15px;
			padding: 10px;
			background: #e8f0fe;
			border-radius: 4px;
		}

		.level-title {
			font-weight: bold;
			margin-bottom: 8px;
			color: #1a73e8;
		}

		.proof-item {
			margin-bottom: 8px;
			padding: 8px;
			background: #fce8e6;
			border-radius: 4px;
		}

		.valid {
			color: #188038;
			font-weight: bold;
		}

		.invalid {
			color: #d93025;
			font-weight: bold;
		}

		footer {
			text-align: center;
			margin-top: 40px;
			color: #666;
			font-size: 14px;
		}

		.info-text {
			font-size: 13px;
			color: #666;
			margin-bottom: 10px;
		}
	</style>
</head>
<body>
	<div class="container">
		<h1>Merkle Root 计算器</h1>
		<div class="main-content">
			<div class="input-section">
				<h2>输入 (2-8 条文本，每行一条)</h2>
				<div class="info-text">请在左侧输入2-8条文本，每行一条。点击下方按钮进行计算。</div>
				<textarea id="leaves" placeholder="tx A
tx B
tx C"></textarea>
				<div>
						<button id="calculateRoot">计算 Root</button>
						<button id="generateProof">生成证明</button>
						<button id="verifyProof">验证证明</button>
						<button id="exportJson" disabled>导出 JSON</button>
					</div>
			</div>
			<div class="output-section">
				<h2>输出结果</h2>
				<div id="output"></div>
			</div>
		</div>
		<footer>
			<p>Go 语言 Web Merkle Root 计算器 | 支持计算 Merkle Root、生成证明和验证证明</p>
		</footer>
	</div>

	<script>
			// 存储最新结果数据
			let currentResult = null;
			
			// 导出JSON文件函数
			function exportJson() {
				if (!currentResult) {
					alert('没有可导出的结果');
					return;
				}
				
				// 创建JSON内容
				const jsonContent = JSON.stringify(currentResult, null, 2);
				
				// 创建Blob对象
				const blob = new Blob([jsonContent], { type: 'application/json' });
				
				// 创建下载链接
				const url = URL.createObjectURL(blob);
				const a = document.createElement('a');
				a.href = url;
				a.download = 'merkle_result_' + new Date().toISOString().slice(0, 19).replace(/:/g, '-') + '.json';
				
				// 触发下载
				document.body.appendChild(a);
				a.click();
				
				// 清理
			document.body.removeChild(a);
				URL.revokeObjectURL(url);
			}
			
			// 添加导出按钮事件监听
			document.getElementById('exportJson').addEventListener('click', exportJson);
			
			// 计算 Merkle Root
		document.getElementById('calculateRoot').addEventListener('click', async function() {
			const leavesText = document.getElementById('leaves').value;
			const leaves = leavesText.split('\n').filter(function(leaf) { return leaf !== ''; });
			
			if (leaves.length < 2 || leaves.length > 8) {
				alert('请输入2-8条文本');
				return;
			}

			try {
				const response = await fetch('/api/root', {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json'
					},
					body: JSON.stringify({ leaves: leaves })
				});

				if (!response.ok) {
					throw new Error('Error: ' + response.status + ' ' + response.statusText);
				}

				const data = await response.json();
				
				// 显示结果
				let outputHtml = '<div class="level"><div class="level-title">Merkle Root:</div>' + data.root + '</div>';
				
				for (let i = 0; i < data.levels.length; i++) {
					let levelTitle;
					if (i === 0) {
						levelTitle = '叶子层 (Level 0)';
					} else if (i === data.levels.length - 1) {
						levelTitle = '根节点 (Level ' + i + ')';
					} else {
						levelTitle = '中间层 (Level ' + i + ')';
					}
					
					outputHtml += '<div class="level"><div class="level-title">' + levelTitle + ':</div>';
					data.levels[i].forEach(function(hash, j) {
						outputHtml += '<div>' + j + ': ' + hash + '</div>';
					});
					outputHtml += '</div>';
				}

				document.getElementById('output').innerHTML = outputHtml;
					// 保存结果数据
					currentResult = data;
					// 启用导出按钮
					document.getElementById('exportJson').disabled = false;
				} catch (error) {
				document.getElementById('output').innerHTML = '<div class="invalid">错误: ' + error.message + '</div>';
			}
		});

		// 生成 Merkle 证明
		document.getElementById('generateProof').addEventListener('click', async function() {
			const leavesText = document.getElementById('leaves').value;
			const leaves = leavesText.split('\n').filter(function(leaf) { return leaf !== ''; });
			
			if (leaves.length < 2 || leaves.length > 8) {
				alert('请输入2-8条文本');
				return;
			}

			const index = prompt('请输入要生成证明的叶子索引 (0-' + (leaves.length - 1) + '):');
			if (index === null) return;
			
			const leafIndex = parseInt(index);
			if (isNaN(leafIndex) || leafIndex < 0 || leafIndex >= leaves.length) {
				alert('无效的索引');
				return;
			}

			try {
				const response = await fetch('/api/proof', {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json'
					},
					body: JSON.stringify({ leaves: leaves, index: leafIndex })
				});

				if (!response.ok) {
					throw new Error('Error: ' + response.status + ' ' + response.statusText);
				}

				const data = await response.json();
				
				// 显示结果
				let outputHtml = '<div class="level"><div class="level-title">Merkle Root:</div>' + data.root + '</div>';
				outputHtml += '<div class="level"><div class="level-title">Leaf Hash:</div>' + data.leaf_hash + '</div>';
				outputHtml += '<div class="level"><div class="level-title">Proof Chain:</div>';
				
				data.proof.forEach(function(item, i) {
					outputHtml += '<div class="proof-item">' + i + ': 方向: ' + item.dir + ', 哈希: ' + item.hash + '</div>';
				});
				outputHtml += '</div>';

				document.getElementById('output').innerHTML = outputHtml;
					// 保存结果数据
					currentResult = data;
					// 启用导出按钮
					document.getElementById('exportJson').disabled = false;
				} catch (error) {
				document.getElementById('output').innerHTML = '<div class="invalid">错误: ' + error.message + '</div>';
			}
		});

		// 验证 Merkle 证明
		document.getElementById('verifyProof').addEventListener('click', async function() {
			const leaf = prompt('请输入要验证的叶子文本:');
			if (leaf === null) return;
			
			const root = prompt('请输入 Merkle Root:');
			if (root === null) return;
			
			const proofJson = prompt('请输入证明链 JSON (例如: [{"dir":"right","hash":"..."},{"dir":"left","hash":"..."}]):');
			if (proofJson === null) return;

			try {
				const proof = JSON.parse(proofJson);
				
				const response = await fetch('/api/verify', {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json'
					},
					body: JSON.stringify({ leaf: leaf, root: root, proof: proof })
				});

				if (!response.ok) {
					throw new Error('Error: ' + response.status + ' ' + response.statusText);
				}

				const data = await response.json();
				
				// 显示结果
				let outputHtml = '<div class="level"><div class="level-title">验证结果:</div>';
				if (data.valid) {
					outputHtml += '<div class="valid">验证通过! 证明有效。</div>';
				} else {
					outputHtml += '<div class="invalid">验证失败! 证明无效。</div>';
				}
				outputHtml += '</div>';

				document.getElementById('output').innerHTML = outputHtml;
					// 保存结果数据
					currentResult = data;
					// 启用导出按钮
					document.getElementById('exportJson').disabled = false;
				} catch (error) {
				document.getElementById('output').innerHTML = '<div class="invalid">错误: ' + error.message + '</div>';
			}
		});
	</script>
</body>
</html>`
	
	tmpl, err := template.New("index.html").Parse(tmplContent)
	if err != nil {
		log.Printf("模板解析错误: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
		return
	}
	
	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Printf("模板执行错误: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
	}
}

func main() {
	// 设置API路由
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/root", handleRoot)
	http.HandleFunc("/api/proof", handleProof)
	http.HandleFunc("/api/verify", handleVerify)

	// 获取端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server is running on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}