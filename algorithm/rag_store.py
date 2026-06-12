"""
RAG 向量存储与检索模块（离线版）
- 使用 sklearn TfidfVectorizer 生成稀疏向量（无需网络，无需 GPU）
- 支持中文文本的字符级 n-gram 分词
- 维护两个索引：医学知识库 + 历史病例库
"""

import os
import json
import logging
import numpy as np
from typing import List, Optional
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.metrics.pairwise import cosine_similarity

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("rag_store")

# 持久化目录
STORE_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "rag_data")
CASES_FILE = os.path.join(STORE_DIR, "cases.json")


class RAGStore:
    """RAG 向量存储管理器（基于 TF-IDF）"""

    def __init__(self, persist_dir: str = STORE_DIR):
        os.makedirs(persist_dir, exist_ok=True)

        # TF-IDF 向量化器（字符级 + 词级 n-gram，适配中文）
        self._vectorizer = TfidfVectorizer(
            analyzer="char_wb",
            ngram_range=(2, 4),
            max_features=5000,
            lowercase=False,
        )

        # 知识库
        self._kb_texts: List[str] = []
        self._kb_metadata: List[dict] = []
        self._kb_matrix = None  # TF-IDF 矩阵

        # 历史病例
        self._case_texts: List[str] = []
        self._case_metadata: List[dict] = []
        self._case_matrix = None

        # 初始化知识库
        self._init_knowledge_base()

        # 加载历史病例
        self._load_cases()

    # ---------- 知识库 ----------

    def _init_knowledge_base(self):
        """加载医学知识库并构建 TF-IDF 矩阵"""
        from rag_knowledge import get_knowledge_texts, get_knowledge_metadata

        texts = get_knowledge_texts()
        metadatas = get_knowledge_metadata()

        if not texts:
            return

        self._kb_texts = texts
        self._kb_metadata = metadatas
        self._kb_matrix = self._vectorizer.fit_transform(texts)
        logger.info(f"医学知识库初始化完成，共 {len(texts)} 条")

    # ---------- 历史病例 ----------

    def _load_cases(self):
        """从 JSON 文件加载历史病例"""
        if not os.path.exists(CASES_FILE):
            return

        try:
            with open(CASES_FILE, "r", encoding="utf-8") as f:
                cases = json.load(f)

            for c in cases:
                doc = self._case_to_text(c)
                self._case_texts.append(doc)
                self._case_metadata.append(c)

            if self._case_texts:
                # 重新构建 TF-IDF 矩阵（知识库 + 病例一起）
                all_texts = self._kb_texts + self._case_texts
                self._vectorizer.fit(all_texts)
                self._kb_matrix = self._vectorizer.transform(self._kb_texts)
                self._case_matrix = self._vectorizer.transform(self._case_texts)

            logger.info(f"加载 {len(cases)} 条历史病例")
        except Exception as e:
            logger.warning(f"加载病例文件失败: {e}")

    def _save_cases(self):
        """保存历史病例到 JSON"""
        try:
            with open(CASES_FILE, "w", encoding="utf-8") as f:
                json.dump(self._case_metadata, f, ensure_ascii=False, indent=2)
        except Exception as e:
            logger.error(f"保存病例文件失败: {e}")

    @staticmethod
    def _case_to_text(case: dict) -> str:
        """将病例转为可检索的文本"""
        return (
            f"肿瘤位置: {case.get('location', '')}。"
            f"肿瘤面积: {case.get('tumor_area', 0)} mm2。"
            f"影像发现: {case.get('findings', '')}。"
            f"诊断结论: {case.get('diagnosis', '')}。"
            f"治疗方案: {case.get('treatment', '')}。"
        )

    def add_case(self, findings: str, diagnosis: str, treatment: str,
                 tumor_area: float = None, location: str = ""):
        """添加一条历史分析病例"""
        metadata = {
            "findings": findings,
            "diagnosis": diagnosis,
            "treatment": treatment,
            "tumor_area": tumor_area or 0,
            "location": location,
        }

        # 避免重复
        doc = self._case_to_text(metadata)
        if doc in self._case_texts:
            logger.info("病例已存在，跳过")
            return

        self._case_texts.append(doc)
        self._case_metadata.append(metadata)

        # 快速更新：重新拟合整个语料库
        all_texts = self._kb_texts + self._case_texts
        self._vectorizer.fit(all_texts)
        self._kb_matrix = self._vectorizer.transform(self._kb_texts)
        self._case_matrix = self._vectorizer.transform(self._case_texts)

        self._save_cases()
        logger.info(f"新增病例 #{len(self._case_texts)}")

    # ---------- 检索 ----------

    def _search(self, query: str, matrix, texts: List[str],
                metadata_list: List[dict], top_k: int = 3) -> List[dict]:
        """在给定矩阵中检索 top_k 相似文档"""
        if matrix is None or matrix.shape[0] == 0:
            return []

        query_vec = self._vectorizer.transform([query])
        similarities = cosine_similarity(query_vec, matrix).flatten()

        if similarities.max() == 0:
            return []

        top_indices = np.argsort(similarities)[::-1][:top_k]

        results = []
        for idx in top_indices:
            score = float(similarities[idx])
            if score < 0.05:  # 过滤极低相关度结果
                continue
            results.append({
                "content": texts[idx],
                "metadata": metadata_list[idx] if idx < len(metadata_list) else {},
                "score": score,
            })
        return results

    def search_knowledge(self, query: str, top_k: int = 3) -> List[dict]:
        """在医学知识库中检索"""
        return self._search(query, self._kb_matrix, self._kb_texts,
                           self._kb_metadata, top_k)

    def search_cases(self, query: str, top_k: int = 2) -> List[dict]:
        """在历史病例库中检索相似病例"""
        return self._search(query, self._case_matrix, self._case_texts,
                           self._case_metadata, top_k)

    def search_all(self, query: str, knowledge_top_k: int = 3,
                   cases_top_k: int = 2) -> dict:
        """统一检索"""
        return {
            "knowledge": self.search_knowledge(query, knowledge_top_k),
            "cases": self.search_cases(query, cases_top_k),
        }

    def get_case_count(self) -> int:
        return len(self._case_texts)

    def get_knowledge_count(self) -> int:
        return len(self._kb_texts)

    def reset_cases(self):
        """清空历史病例"""
        self._case_texts = []
        self._case_metadata = []
        self._case_matrix = None
        if os.path.exists(CASES_FILE):
            os.remove(CASES_FILE)
        logger.info("历史病例已清空")

    def reset_knowledge(self):
        """重建知识库"""
        self._kb_texts = []
        self._kb_metadata = []
        self._kb_matrix = None
        self._init_knowledge_base()


# ---------- 全局单例 ----------

_store: Optional[RAGStore] = None


def get_store() -> RAGStore:
    """获取 RAGStore 单例"""
    global _store
    if _store is None:
        _store = RAGStore()
    return _store


def reset_store():
    """重置 RAGStore"""
    global _store
    _store = None


if __name__ == "__main__":
    store = get_store()
    print(f"知识库: {store.get_knowledge_count()} 条")
    print(f"病例: {store.get_case_count()} 条")

    # 测试检索
    results = store.search_all("肺部结节 分叶状 毛刺 CT影像 诊断")
    print("\n=== 知识库结果 ===")
    for r in results["knowledge"]:
        cat = r["metadata"].get("category", "?")
        print(f"  [{cat}] (相似度:{r['score']:.3f}) {r['content'][:60]}...")

    print("\n=== 历史病例 ===")
    for r in results["cases"]:
        print(f"  (相似度:{r['score']:.3f}) {r['content'][:60]}...")
