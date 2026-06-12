from fastapi import FastAPI
from fastapi.responses import JSONResponse
import os
import json
import base64
from app import predict_tumor, process_analysis_result
import uuid
import requests

app = FastAPI()

def download_image(url: str) -> str:
    """下载图片到临时文件"""
    temp_file = f"temp_{uuid.uuid4().hex}.png"
    response = requests.get(url)
    with open(temp_file, "wb") as f:
        f.write(response.content)
    return temp_file

@app.post("/predict")
async def predict(image_url: str):
    # try:
        # 下载图片到临时文件
        temp_file = download_image(image_url)
        
        # 调用预测函数
        pred_mask, tumor_area, marked_img_path ,marked_path= predict_tumor(temp_file)
        
        # 处理分析结果
        findings, diagnosis, treatment_suggestions = process_analysis_result(tumor_area, marked_img_path)
 
        
        # 读取生成的对比图
        with open(marked_path, "rb") as image_file:
            encoded_image = base64.b64encode(image_file.read()).decode('utf-8')
        
        # 清理临时文件
        os.remove(temp_file)
        os.remove(marked_img_path)
        os.remove(marked_img_path.replace("_marked_only.png", "_marked.png"))
        
        return JSONResponse(content={
            "findings": findings,
            "diagnosis": diagnosis,
            "treatment_suggestions": treatment_suggestions,
            "comparison_image": encoded_image
        })
        
    # except Exception as e:
    #     return JSONResponse(
    #         status_code=500,
    #         content={"status": "error", "message": str(e)}
        # )

# if __name__ == "__main__":
#     import uvicorn
#     uvicorn.run(app, host="0.0.0.0", port=8000)
