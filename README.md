# 🏥 肿瘤检测与分析平台

基于深度学习的 CT 影像肿瘤分割与 AI 辅助诊断系统，集成 RAG（检索增强生成）提升诊断精准度。

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vue.js)](https://vuejs.org/)
[![Python](https://img.shields.io/badge/Python-3.8~3.11-3776AB?logo=python)](https://www.python.org/)

---

## 功能简介

- 🔐 用户注册/登录，JWT 认证，邮箱验证码找回密码
- 📋 患者信息增删改查，支持性别/分析状态筛选和模糊搜索
- 📤 CT 图像上传至阿里云 OSS
- 🧠 EfficientNet-UNet 自动分割肿瘤区域
- 🤖 千问大模型（Qwen-VL）生成诊断报告和治疗建议
- 🧠 **RAG 增强诊断** —— 检索医学知识库 + 历史相似病例，注入 Prompt 提升诊断精准度
- 📊 历史分析记录查看与删除

---

## 系统架构

```
浏览器 → Vue 前端 (:5173) → Go 后端 (:8080) → FastAPI 算法 (:8000)
                                   ↓                ↓
                             MySQL + Redis    千问大模型 API
                                   ↓                ↓
                             阿里云 OSS       RAG 知识库
                                         (医学知识 + 历史病例)
```

### 诊断流程

```
CT 图像上传
  → UNet 肿瘤分割（定位 + 面积计算）
  → RAG 检索：TF-IDF 语义匹配 → 医学知识库 + 历史相似病例
  → 增强 Prompt：医学知识 + 历史病例 + CT 图像 → 千问 VL 模型
  → 结构化诊断报告（findings / diagnosis / treatment）
  → 结果存入 RAG 病例库（自学习，下次分析时作为参考）
```

---

## 🧠 RAG 增强诊断

系统集成 **RAG（检索增强生成，Retrieval-Augmented Generation）** 来解决大模型"凭空诊断"的问题：

### 核心组件

| 组件 | 说明 |
|------|------|
| **医学知识库** | 22 条结构化医学知识，覆盖肺腺癌、鳞癌、小细胞肺癌、肝细胞癌、胰腺癌、胶质瘤等常见肿瘤的 CT 影像特征、TNM 分期、治疗指南 |
| **TF-IDF 语义检索** | 基于 `scikit-learn` 的字符级 n-gram 向量化，将肿瘤特征（位置、大小、形态关键词）转为语义向量，检索最相关的医学知识和历史病例 |
| **历史病例自学习** | 每次诊断完成后，结果自动存入 `algorithm/rag_data/cases.json`。下一次分析相似病例时，这些历史记录会作为参考注入 Prompt |
| **增强 Prompt** | 将检索到的医学知识 + 历史相似病例 + 肿瘤面积组合成上下文丰富的 Prompt，使千问 VL 模型能基于"参考资料"而非仅凭记忆作答 |

### 知识库覆盖范围

| 部位 | 覆盖肿瘤 |
|------|----------|
| 肺部 | 肺腺癌、肺鳞癌、小细胞肺癌、肺大细胞癌、良性结节、转移瘤、胸腺瘤 |
| 肝脏 | 肝细胞癌、肝血管瘤、肝转移瘤、肝囊肿 |
| 肾脏 | 肾细胞癌（透明/乳头/嫌色） |
| 胰腺 | 胰腺导管腺癌 |
| 脑部 | 胶质瘤（低/高级别）、脑膜瘤、脑转移瘤 |
| 纵隔 | 淋巴瘤、畸胎瘤 |
| 骨骼 | 骨肉瘤 |
| 通用 | TNM 分期标准、肿瘤治疗原则、CT 读片基础 |

### 自学习机制

```
第一次分析：知识库 → 千问 VL → 诊断 A → 存入病例库
第二次分析：知识库 + [诊断 A] → 千问 VL → 诊断 B → 存入病例库
...
第 N 次分析：知识库 + [诊断 A, B, C, ...] → 千问 VL → 更精准的诊断
```

> 📁 知识库代码：`algorithm/rag_knowledge.py`，检索逻辑：`algorithm/rag_store.py`，Prompt 构建：`algorithm/rag_retriever.py`
>
> 运行时数据存储在 `algorithm/rag_data/`，启动服务即自动初始化，无需额外配置。TF-IDF 纯本地计算，不依赖外部 Embedding API，零网络开销。

### 容错设计

- RAG 模块导入失败 → 自动回退到原始 Basic Prompt，不影响诊断主流程
- 检索异常 → 降级为默认 Prompt，诊断功能正常
- 肿瘤面积为 0 → 直接返回"未发现肿瘤"，不触发 LLM 调用
- 病例去重 → 精确匹配 + 语义相似度双重检查，避免冗余存储

---

## ⚠️ 克隆项目后必须配置的内容

以下服务和配置**不会**包含在代码中，需要你自己申请和配置：

### 必须准备的服务清单

| 序号 | 服务 | 用途 | 是否必须 | 获取方式 |
|------|------|------|----------|----------|
| 1 | MySQL | 存储用户、患者、分析记录 | ✅ 必须 | 自建或云数据库 |
| 2 | Redis | Token 缓存、验证码、数据缓存 | ✅ 必须 | 自建或云服务 |
| 3 | 阿里云 OSS | 存储 CT 影像图片 | ✅ 必须 | [阿里云 OSS 控制台](https://oss.console.aliyun.com/) |
| 4 | 千问大模型 API Key | AI 影像分析（生成诊断报告） | ✅ 必须 | [阿里云 DashScope](https://dashscope.aliyun.com/) |
| 5 | SMTP 邮箱服务 | 发送注册验证码 | ⚠️ 可选 | QQ邮箱/Gmail/企业邮箱等 |
| 6 | 深度学习模型文件 | EfficientNet-UNet 肿瘤分割 | ✅ 必须 | 自行训练（下方有说明） |
| 7 | RAG 知识库 | 无需配置，启动算法服务即自动初始化 | 🤖 自动 | 内置 22 条医学知识 |

---

### 第一步：创建环境变量文件

```bash
# 复制模板（二选一，推荐用 backend 目录下的）
cp backend/.env.example backend/.env
```

然后编辑 `backend/.env`，填入你自己的真实配置：

```ini
# ========== 数据库（必填）==========
DB_HOST=127.0.0.1              # 你的 MySQL IP 地址
DB_PORT=3306
DB_USER=你的数据库用户名
DB_PASS=你的数据库密码
DB_NAME=tumor                  # 数据库名，可以不改

# ========== Redis（必填）==========
REDIS_ADDR=127.0.0.1:6379      # 你的 Redis 地址
REDIS_PASSWORD=                # Redis 密码，没有则留空
REDIS_DB=0

# ========== JWT 密钥（必填）==========
# 用以下命令生成随机密钥：openssl rand -base64 32
JWT_SECRET=替换为你的随机密钥

# ========== 邮件服务（可选，用于发送验证码）==========
MAIL_HOST=smtp.qq.com                    # SMTP 服务器地址
MAIL_PORT=465                            # 端口（QQ邮箱用465，Gmail用587）
MAIL_USERNAME=你的邮箱@qq.com
MAIL_PASSWORD=你的SMTP授权码              # 注意：QQ邮箱用授权码，不是QQ密码
MAIL_ENCRYPTION=ssl
MAIL_FROM_ADDRESS=你的邮箱@qq.com
MAIL_FROM_NAME="肿瘤检测系统"

# ========== 阿里云 OSS（必填，用于存储上传的CT图片）==========
OSS_ENDPOINT=https://oss-cn-xxx.aliyuncs.com    # 改为你的 OSS endpoint
OSS_ACCESS_KEY_ID=你的AccessKey ID
OSS_ACCESS_KEY_SECRET=你的AccessKey Secret
OSS_BUCKET_NAME=你的Bucket名称

# ========== 算法服务地址 ==========
ALGORITHM_SERVICE_URL=http://127.0.0.1:8000/predict
```

### 第二步：设置千问大模型 API Key

```bash
# 在终端中设置环境变量（启动算法服务前执行）
export DASHSCOPE_API_KEY="你的千问API密钥"
```

> 📌 申请地址：[阿里云 DashScope 控制台](https://dashscope.console.aliyun.com/)

### 第三步：创建数据库

```sql
-- 连接 MySQL 后执行
CREATE DATABASE tumor DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

首次启动后端时，GORM 会自动创建所有表结构。

### 第四步：准备深度学习模型文件

模型文件因体积较大未包含在仓库中，需自行准备并放置在 `algorithm/` 目录下：

| 文件 | 大小 | 说明 | 放置位置 |
|------|------|------|----------|
| `efficientnet_unet_final.h5` | ~73MB | 训练好的肿瘤分割模型 | `algorithm/saved_model/` |
| `EU_Test.h5` | ~25MB | 测试用模型（可选） | `algorithm/` |

**获取方式：**

1. **自行训练**：使用 `algorithm/EfficientNet-UNet-master/train.py` 训练
   - 需要准备 CT 图像训练集（放入 `data/train/`）
   - 需要准备标注数据（放入 `data/label/`）
   - 训练完成后模型保存在 `saved_model/efficientnet_unet/`

2. **使用预训练权重**：从 EfficientNet-UNet 官方获取预训练权重并转换

### 第五步：开通阿里云 OSS

1. 登录 [阿里云 OSS 控制台](https://oss.console.aliyun.com/)
2. 创建 Bucket（建议选择"标准存储"、公共读或私有）
3. 在 RAM 控制台创建 AccessKey
   - **建议使用子账号**，仅授予 OSS 读写权限（最小权限原则）
4. 将 AccessKey ID 和 Secret 填入 `backend/.env`

---

## 启动步骤

### 环境要求

| 组件 | 版本要求 | 说明 |
|------|----------|------|
| Go | ≥ 1.23 | 后端 |
| Node.js | ≥ 18 | 前端 |
| Python | 3.8 ~ 3.11 | 算法服务（TensorFlow 2.11 不支持 3.12+） |
| MySQL | ≥ 5.7 | 数据库 |
| Redis | ≥ 6.0 | 缓存 |

### 1. 启动后端

```bash
cd backend

# 安装依赖
go mod tidy

# 启动（默认监听 :8080）
go run main.go
```

### 2. 启动算法服务

```bash
cd algorithm

# 安装 Python 依赖
pip install -r requirements.txt

# 设置千问 API Key
export DASHSCOPE_API_KEY="你的密钥"

# 启动 FastAPI 服务（默认监听 :8000）
# 首次启动时 RAG 知识库自动初始化
uvicorn api:app --host 0.0.0.0 --port 8000
```

### 3. 启动前端

```bash
cd frontend

# 安装依赖
npm install

# 开发模式启动（默认监听 :5173）
npm run dev
```

启动后访问 `http://localhost:5173` 即可使用。

---

## 生产环境部署注意事项

1. **启用 HTTPS**：使用 Nginx 反向代理 + Let's Encrypt 证书，医疗数据传输必须加密
2. **修改 CORS**：编辑 `backend/routes/api.go`，将 `AllowOrigins` 改为你的前端域名
3. **修改前端 API 地址**：编辑 `frontend/.env.production` 中的 `VITE_API_BASE_URL`
4. **JWT 密钥**：生成强随机密钥，不要使用默认值
5. **数据库安全**：使用独立数据库用户，限制 IP 访问
6. **OSS 安全**：使用子账号 AccessKey，开启 HTTPS 访问
7. **RAG 数据备份**：定期备份 `algorithm/rag_data/cases.json`，防止历史病例丢失
8. **不要将 `.env` 文件提交到 Git**

---

## License

[MIT](LICENSE)

---

## 免责声明

本系统仅供学术研究和学习参考。AI 生成的诊断报告**不能替代**专业医生的诊断意见，实际临床使用需经专业医疗机构审核批准。
