"""
RAG 检索器 —— 整合知识库 + 历史病例检索，构建增强 Prompt

流程:
    1. 根据肿瘤特征构造检索查询
    2. 并行检索医学知识库 + 历史相似病例
    3. 构建包含参考上下文的增强 Prompt
    4. 分析完成后将结果存入病例库（自学习）
"""

import logging
from typing import Optional

from rag_store import get_store, RAGStore

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("rag_retriever")


def build_search_query(tumor_area: float, findings_hint: str = "") -> str:
    """
    根据肿瘤面积和已有信息构造搜索查询

    Args:
        tumor_area: 肿瘤面积 (mm²)
        findings_hint: 附加发现线索（如从UNet分割结果中提取的特征）
    """
    parts = []

    # 肿瘤大小分类
    if tumor_area > 0:
        approx_diameter = (tumor_area ** 0.5) * 2  # 粗略估算直径
        if approx_diameter < 10:
            parts.append("小结节")
        elif approx_diameter < 30:
            parts.append("中等大小肿块")
        else:
            parts.append("较大肿瘤")

    # 通用CT影像检索词
    parts.append("CT影像 肿瘤 诊断 鉴别")

    if findings_hint:
        parts.append(findings_hint)

    # 默认覆盖肺部常见肿瘤类型
    parts.append("肺癌 肺结节 肿瘤类型 CT特征 治疗建议")

    return " ".join(parts)


def build_enhanced_prompt(
    tumor_area: float,
    knowledge_results: list,
    case_results: list,
    base_prompt: Optional[str] = None,
) -> str:
    """
    构建包含RAG上下文的增强 Prompt

    Args:
        tumor_area: 肿瘤面积 (mm²)
        knowledge_results: 知识库检索结果
        case_results: 历史病例检索结果
        base_prompt: 基础 prompt（为空则使用默认prompt）
    """
    sections = []

    # ── 医学知识参考 ──
    if knowledge_results:
        sections.append("【参考医学知识】")
        for i, item in enumerate(knowledge_results, 1):
            category = item.get("metadata", {}).get("category", "医学知识")
            score = item.get("score", 0)
            content = item.get("content", "")
            sections.append(f"{i}. [{category}]（相关度: {score:.0%}）\n{content}")
    else:
        sections.append("【参考医学知识】\n暂无匹配的医学知识条目，请基于通用医学知识判断。")

    # ── 历史相似病例 ──
    if case_results:
        sections.append("\n【历史相似病例】")
        for i, item in enumerate(case_results, 1):
            metadata = item.get("metadata", {})
            score = item.get("score", 0)
            sections.append(
                f"{i}. （相似度: {score:.0%}）\n"
                f"   发现: {metadata.get('findings', 'N/A')}\n"
                f"   诊断: {metadata.get('diagnosis', 'N/A')}\n"
                f"   治疗: {metadata.get('treatment', 'N/A')}"
            )
    else:
        sections.append("\n【历史相似病例】\n暂无相似历史病例。")

    # ── 当前肿瘤信息 ──
    tumor_info = f"\n【当前患者CT信息】\n肿瘤面积约为 {int(tumor_area)} mm²。" if tumor_area > 0 else ""
    if tumor_info:
        sections.append(tumor_info)

    # ── 分析任务 ──
    task = base_prompt or (
        "请分析图中红色标记区域的CT影像，输出以下内容：\n"
        "1. 红色所在位置的具体解剖描述（findings）\n"
        "2. 红色标记区域最可能的肿瘤类型及鉴别诊断（diagnosis）\n"
        "3. 基于以上参考知识，给出详细的治疗建议和治疗方案（treatment_suggestions）\n\n"
        "要求：\n"
        "- 结合上述参考医学知识和历史病例进行分析\n"
        "- 每个字段必须有一句以上详细描述\n"
        "- 以JSON格式返回，包含 findings、diagnosis、treatment_suggestions 三个字段\n"
        "- 如果肿瘤面积为0，findings应为'未发现肿瘤'"
    )
    sections.append(f"\n【分析任务】\n{task}")

    return "\n".join(sections)


def retrieve_and_build_prompt(
    tumor_area: float,
    findings_hint: str = "",
    store: Optional[RAGStore] = None,
) -> tuple:
    """
    一站式 RAG 检索 + Prompt 构建

    Args:
        tumor_area: 肿瘤面积 (mm²)
        findings_hint: 图像分析提示（如肿瘤位置描述）
        store: RAGStore 实例

    Returns:
        (enhanced_prompt: str, retrieval_context: dict)
        retrieval_context 包含原始的检索结果，用于后续分析后存入病例库
    """
    if store is None:
        store = get_store()

    query = build_search_query(tumor_area, findings_hint)
    logger.info(f"RAG 检索查询: {query}")

    results = store.search_all(query, knowledge_top_k=3, cases_top_k=2)

    knowledge_count = len(results["knowledge"])
    case_count = len(results["cases"])
    logger.info(f"检索完成: 知识库 {knowledge_count} 条, 历史病例 {case_count} 条")

    enhanced_prompt = build_enhanced_prompt(
        tumor_area=tumor_area,
        knowledge_results=results["knowledge"],
        case_results=results["cases"],
    )

    return enhanced_prompt, results


def save_analysis_to_cases(
    findings: str,
    diagnosis: str,
    treatment: str,
    tumor_area: float = 0,
    location: str = "",
    store: Optional[RAGStore] = None,
):
    """
    分析完成后将结果存入历史病例库（实现 RAG 自学习）
    """
    if store is None:
        store = get_store()

    # 只保存有实际发现的病例
    if "未发现肿瘤" in findings or "未检测到" in findings:
        logger.info("未检测到肿瘤，跳过病例保存")
        return

    # 避免重复保存 — 检查是否已存在高度相似的病例
    existing = store.search_cases(f"{findings} {diagnosis}", top_k=1)
    if existing and existing[0].get("score", 0) > 0.95:
        logger.info("已存在高度相似病例，跳过保存")
        return

    store.add_case(
        findings=findings,
        diagnosis=diagnosis,
        treatment=treatment,
        tumor_area=tumor_area,
        location=location,
    )
    logger.info(f"病例已保存到知识库，当前共 {store.get_case_count()} 条历史病例")


if __name__ == "__main__":
    # 测试
    prompt, ctx = retrieve_and_build_prompt(tumor_area=150.5, findings_hint="右上肺 分叶状")
    print(prompt)
    print(f"\n---\n知识库命中: {len(ctx['knowledge'])} 条")
    print(f"病例命中: {len(ctx['cases'])} 条")
