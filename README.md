# Web Merkle Root 计算器

这是一个基于 Go 语言开发的 Web 版 Merkle Root 计算器，支持计算 Merkle 根、生成 Merkle 证明和验证 Merkle 证明功能。

## 功能特性

- **计算 Merkle Root**：输入 2-8 条文本，计算并显示各层哈希值和最终的 Merkle 根
- **生成 Merkle 证明**：为指定索引的叶子节点生成包含方向信息的证明链
- **验证 Merkle 证明**：根据叶子文本、Merkle 根和证明链验证证明的有效性
- **响应式设计**：提供美观且易用的 Web 界面
- **错误处理**：完善的输入验证和错误提示机制

## 技术栈

- **后端**：Go 语言标准库（net/http, html/template, crypto/sha256）
- **前端**：HTML5, CSS3, JavaScript（原生）

## 输入限制

- 叶子数量：2-8 条
- 单条叶子最大长度：1KB（1024 字符）
- 总输入大小上限：8KB
- 支持空字符串输入
- 支持重复值

## 快速开始

### 1. 安装 Go 环境

确保您的系统已安装 Go 1.25.3 或更高版本。

### 2. 克隆项目

```bash
git clone <repository-url>
cd WebMerkleRoot
```

### 3. 运行项目

```bash
go run main.go
```

默认情况下，服务器将在 `http://localhost:8080` 启动。您可以通过设置环境变量 `PORT` 来自定义端口：

```bash
SET PORT=9000  # Windows
go run main.go
```

## API 接口说明

### 1. 计算 Merkle Root

**URL**: `/api/root`
**方法**: `POST`
**请求格式**:
```json
{
  "leaves": ["tx A", "tx B", "tx C"]
}
```

**响应格式**:
```json
{
  "root": "be8a14289f4a2d6a2bd921c787a5a934cdab06cd210a1caf9dcb1a6b27f4a9ec",
  "levels": [
    ["0f9953d2c55cd81d889bc0f758c9bd4f0a6c6b42d70fa8fc784d8e5d20bc0098", "ca27083fd950a3e468ee0cf45ad6e37939452f93e38cc3c0911a580002fc7367", "ce1caf5ee19b65153fbc95421611a4c187598cf853ab2dd3eec7cae8f3d5b87d"],
    ["bf5eaa5bcb32881e3a34ed13e1ef17cb09582370b2e092be4c970b3406ee6bdd", "2983ed6c630ef96d1f24e9c14bec1815d6deb0a6fdbb2c3fe4f77214319c28e1"],
    ["be8a14289f4a2d6a2bd921c787a5a934cdab06cd210a1caf9dcb1a6b27f4a9ec"]
  ]
}
```

### 2. 生成 Merkle 证明

**URL**: `/api/proof`
**方法**: `POST`
**请求格式**:
```json
{
  "leaves": ["tx A", "tx B", "tx C"],
  "index": 2
}
```

**响应格式**:
```json
{
  "root": "be8a14289f4a2d6a2bd921c787a5a934cdab06cd210a1caf9dcb1a6b27f4a9ec",
  "leaf_hash": "ce1caf5ee19b65153fbc95421611a4c187598cf853ab2dd3eec7cae8f3d5b87d",
  "proof": [
    {"dir": "right", "hash": "ce1caf5ee19b65153fbc95421611a4c187598cf853ab2dd3eec7cae8f3d5b87d"},
    {"dir": "left", "hash": "bf5eaa5bcb32881e3a34ed13e1ef17cb09582370b2e092be4c970b3406ee6bdd"}
  ]
}
```

### 3. 验证 Merkle 证明

**URL**: `/api/verify`
**方法**: `POST`
**请求格式**:
```json
{
  "leaf": "tx C",
  "root": "be8a14289f4a2d6a2bd921c787a5a934cdab06cd210a1caf9dcb1a6b27f4a9ec",
  "proof": [
    {"dir": "right", "hash": "ce1caf5ee19b65153fbc95421611a4c187598cf853ab2dd3eec7cae8f3d5b87d"},
    {"dir": "left", "hash": "bf5eaa5bcb32881e3a34ed13e1ef17cb09582370b2e092be4c970b3406ee6bdd"}
  ]
}
```

**响应格式**:
```json
{
  "valid": true
}
```

## 哈希规则

1. **叶子节点哈希**：对原始 UTF-8 字节进行 SHA256 哈希计算
2. **父节点哈希**：将左右子节点的二进制哈希值拼接（左在前，右在后），然后计算 SHA256 哈希
3. **奇数处理**：当某层节点数为奇数时，复制最后一个节点与自身配对
4. **输出格式**：所有哈希值以小写十六进制字符串形式输出

## 验证示例

### 样例 A：计算 Merkle Root

**输入叶子**：
```
tx A
tx B
tx C
```

**预期 Merkle Root**：
`be8a14289f4a2d6a2bd921c787a5a934cdab06cd210a1caf9dcb1a6b27f4a9ec`

### 样例 B：生成和验证证明

**目标叶子**：`tx C`（索引 2）
**证明链**：
- 方向: right, 哈希: ce1caf5ee19b65153fbc95421611a4c187598cf853ab2dd3eec7cae8f3d5b87d
- 方向: left, 哈希: bf5eaa5bcb32881e3a34ed13e1ef17cb09582370b2e092be4c970b3406ee6bdd

## 错误处理

服务器会对以下情况返回相应的错误信息：

- 请求方法不正确：返回 405 Method Not Allowed
- 请求格式无效：返回 400 Bad Request
- 叶子数量超出限制（2-8）：返回 400 Bad Request
- 单条叶子长度超过 1KB：返回 400 Bad Request
- 索引越界：返回 400 Bad Request

## 测试文件使用说明

### 1. PowerShell 测试脚本（test_merkle_api.ps1）

**功能说明**：这是一个自动化测试脚本，用于测试 Web Merkle Root 计算器的所有 API 端点。

**使用前提**：
- 需要在 Windows 环境下运行 PowerShell
- 确保服务器已在 `http://localhost:8080` 启动

**使用方法**：
1. 打开 PowerShell 终端
2. 导航到项目目录
3. 执行以下命令：
   ```powershell
   .\test_merkle_api.ps1
   ```

**测试内容**：
- 测试 `/api/root` 端点的基本功能
- 测试 `/api/proof` 端点的证明生成功能
- 测试 `/api/verify` 端点的验证功能
- 执行完整的集成测试流程

### 2. 测试脚本文档（test_scripts.md）

**功能说明**：包含详细的测试场景描述、curl 命令示例和 PowerShell 测试命令示例。

**主要内容**：
- 各个 API 端点的测试场景
- 使用 curl 命令的测试示例
- 使用 PowerShell Invoke-RestMethod 的测试示例
- 预期响应格式和结果

**使用方法**：直接打开文件查看，根据需要复制并执行相应的测试命令。

### 测试注意事项

1. 运行测试前，请确保 Web 服务器已启动并正在监听 8080 端口
2. 测试过程中会发送多个 API 请求，确保服务器正常运行
3. 如服务器端口不是 8080，请修改测试脚本中的服务器地址
