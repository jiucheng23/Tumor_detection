import tensorflow as tf
from tensorflow.keras.models import load_model
from tensorflow.keras.layers import Layer


class FixedDropout(Layer):
    def __init__(self, rate, noise_shape=None, seed=None, **kwargs):
        super(FixedDropout, self).__init__(**kwargs)
        self.rate = rate
        self.noise_shape = noise_shape
        self.seed = seed
        
    def call(self, inputs, training=None):
        if training:
            return tf.nn.dropout(
                inputs, 
                rate=self.rate, 
                noise_shape=self.noise_shape,
                seed=self.seed
            )
        return inputs
        
    def get_config(self):
        config = super().get_config()
        config.update({
            'rate': self.rate,
            'noise_shape': self.noise_shape,
            'seed': self.seed
        })
        return config


custom_objects = {'FixedDropout': FixedDropout}
model = load_model('saved_model/efficientnet_unet_final.h5', custom_objects=custom_objects)

import cv2
import numpy as np
import matplotlib.pyplot as plt

def preprocess_image(image_path):
    """预处理输入图像"""
    img = cv2.imread(image_path)
    img = cv2.cvtColor(img, cv2.COLOR_BGR2RGB)
    img = cv2.resize(img, (512, 512))
    img = img / 255.0  
    return np.expand_dims(img, axis=0)  

def postprocess_mask(pred_mask):
    """后处理预测结果"""
    pred_mask = np.squeeze(pred_mask)  
    pred_mask = (pred_mask > 0.5).astype(np.uint8) * 255  
    return pred_mask

def visualize_results(original_img, pred_mask, image_path):
    contours, _ = cv2.findContours(pred_mask, cv2.RETR_TREE, cv2.CHAIN_APPROX_SIMPLE)
    marked_img = original_img.copy()
    cv2.drawContours(marked_img, contours, -1, (255, 0, 0), 2)  
    overlay = marked_img.copy()
    cv2.fillPoly(overlay, contours, (255, 0, 0))  
    marked_img = cv2.addWeighted(overlay, 0.3, marked_img, 0.7, 0)  

    plt.figure(figsize=(18, 6))
    plt.subplot(1, 3, 1)
    plt.title('Original Image')
    plt.imshow(original_img)
    plt.axis('off')
    
    plt.subplot(1, 3, 2)
    plt.title('Tumor Marked on Original')
    plt.imshow(marked_img)
    plt.axis('off')
    
    plt.subplot(1, 3, 3)
    plt.title('Tumor Mask')
    plt.imshow(pred_mask, cmap='gray')
    plt.axis('off')
    
    tumor_area_px = sum(cv2.contourArea(cnt) for cnt in contours)
    
    mm_per_pixel = 0.5  
    tumor_area_mm2 = tumor_area_px * (mm_per_pixel ** 2)
    
   
    output_path = os.path.splitext(image_path)[0] + "_marked.png"
    plt.savefig(output_path, dpi=300, bbox_inches='tight')
    plt.close()
    
    marked_only_path = os.path.splitext(image_path)[0] + "_marked_only.png"
    plt.figure(figsize=(6, 6))
    plt.imshow(marked_img)
    plt.axis('off')
    plt.savefig(marked_only_path, dpi=300, bbox_inches='tight')
    plt.close()
    
    return tumor_area_mm2, marked_only_path, output_path

def predict_tumor(image_path):
    """肿瘤分割全流程"""

    input_data = preprocess_image(image_path)
    original_img = cv2.cvtColor(cv2.imread(image_path), cv2.COLOR_BGR2RGB)
    

    pred = model.predict(input_data)
    

    pred_mask = postprocess_mask(pred)
    

    tumor_area, marked_only_path, marked_path = visualize_results(
        cv2.resize(original_img, (512, 512)),
        pred_mask,
        os.path.basename(image_path)  
    )
    return pred_mask, tumor_area, marked_only_path, marked_path


import os
import base64
import logging
from openai import OpenAI
import json

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("app")

# 默认基础 Prompt（当 RAG 不可用时使用）
BASIC_PROMPT = '''输出图中红色的地方的下面内容
    1. 红色所在位置(findings)
    2. 红色所在的地方最可能的肿瘤类型(diagnosis)
    3. 治疗建议(treatment_suggestions)
    请以JSON格式返回，包含以上三个字段，每个字段必须有文字，每个一句详细的话概括'''


def _get_rag_enhanced_prompt(tumor_area: float, findings_hint: str = "") -> str:
    """
    尝试获取 RAG 增强 Prompt，失败时返回默认 Prompt
    """
    try:
        from rag_retriever import retrieve_and_build_prompt
        enhanced_prompt, _ = retrieve_and_build_prompt(
            tumor_area=tumor_area,
            findings_hint=findings_hint,
        )
        logger.info("RAG 增强 Prompt 构建成功")
        return enhanced_prompt
    except ImportError as e:
        logger.warning(f"RAG 模块导入失败，使用默认 Prompt: {e}")
        return BASIC_PROMPT
    except Exception as e:
        logger.warning(f"RAG 检索失败，使用默认 Prompt: {e}")
        return BASIC_PROMPT


def _save_to_rag_cases(findings: str, diagnosis: str, treatment: str, tumor_area: float):
    """
    分析完成后将结果存入 RAG 历史病例库（自学习）
    """
    try:
        from rag_retriever import save_analysis_to_cases
        save_analysis_to_cases(
            findings=findings,
            diagnosis=diagnosis,
            treatment=treatment,
            tumor_area=tumor_area,
        )
    except ImportError:
        pass  # RAG 模块不可用时静默跳过
    except Exception as e:
        logger.warning(f"保存病例到 RAG 知识库失败: {e}")


def analyze_image(image_path, prompt=None):
    try:
        api_key = os.getenv("DASHSCOPE_API_KEY", "")
        client = OpenAI(
            api_key=api_key,
            base_url="https://dashscope.aliyuncs.com/compatible-mode/v1"
        )
        
 
        with open(image_path, "rb") as f:
            base64_img = base64.b64encode(f.read()).decode('utf-8')
        

        completion = client.chat.completions.create(
            model="qwen-vl-plus",
            messages=[{"role": "user", "content": [
                {"type": "text", "text": prompt},
                {"type": "image_url", 
                 "image_url": {"url": f"data:image/png;base64,{base64_img}"}}
            ]}]
        )
        return completion.choices[0].message.content
        
    except Exception as e:
        return {"error": str(e)}

def process_analysis_result(tumor_area, img_path):
    """处理分析结果并返回标准化数据（集成 RAG 增强 Prompt）"""
    if int(tumor_area) == 0:
        findings = '未发现肿瘤'
        diagnosis = "无"
        treatment_suggestions = "建议定期进行影像学检查，如CT、MRI或超声波，以监测是否有任何新的变化或发展"
        return findings, diagnosis, treatment_suggestions
    else:
        # ── 使用 RAG 增强 Prompt ──
        enhanced_prompt = _get_rag_enhanced_prompt(
            tumor_area=tumor_area,
            findings_hint=f"肿瘤面积{int(tumor_area)}mm² CT影像分析",
        )

        result = analyze_image(img_path, prompt=enhanced_prompt)
        if isinstance(result, dict):
            return json.dumps(result, ensure_ascii=False)
        else:
            logger.info(f"千问原始响应: {result[:200]}...")
            result = result.split("}")[0] + "}"
            cleaned_data = result.strip().replace('`', '').replace('json\n', '')
            data = json.loads(cleaned_data)
            findings = data['findings'] + f' 肿瘤大小约为{int(tumor_area)} mm²'
            diagnosis = data['diagnosis']
            treatment_suggestions = data['treatment_suggestions']

            # ── 将成功分析存入历史病例库（RAG 自学习）──
            _save_to_rag_cases(
                findings=data['findings'],
                diagnosis=diagnosis,
                treatment=treatment_suggestions,
                tumor_area=tumor_area,
            )

            return findings, diagnosis, treatment_suggestions

if __name__ == '__main__':
    # 本地测试示例：将 CT 图片路径替换为你的本地文件
    # test_image = "path/to/your/ct_image.png"
    # pred_mask, tumor_area, marked_only_path, marked_path = predict_tumor(test_image)
    # findings, diagnosis, treatment_suggestions = process_analysis_result(tumor_area, img_path=marked_only_path)
    print("请通过 FastAPI 端点调用: uvicorn api:app --host 0.0.0.0 --port 8000")
