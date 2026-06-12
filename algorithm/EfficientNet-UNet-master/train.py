import tensorflow as tf
from efficientnet_unet.build_eunet import efficientnet_unet
import os
import glob

# 检查GPU可用性
gpus = tf.config.list_physical_devices('GPU')
if gpus:
    try:
        # 设置GPU内存按需增长
        for gpu in gpus:
            tf.config.experimental.set_memory_growth(gpu, True)
        print(f"检测到 {len(gpus)} 个GPU设备，已启用GPU加速")
    except RuntimeError as e:
        print(e)
else:
    print("警告: 未检测到GPU设备，将使用CPU运行，训练速度会较慢")

# 配置参数
BATCH_SIZE = 8
EPOCHS = 10
INPUT_SHAPE = (512, 512, 3)  # 根据实际数据调整
NUM_CLASSES = 1  
LEARNING_RATE = 1e-4
MODEL_SAVE_PATH = 'saved_model/efficientnet_unet'

# 数据增强
def augment_data(image, mask):
    # 随机水平翻转
    if tf.random.uniform(()) > 0.5:
        image = tf.image.flip_left_right(image)
        mask = tf.image.flip_left_right(mask)
    
    # 随机旋转
    angle = tf.random.uniform((), minval=0, maxval=4, dtype=tf.int32)
    image = tf.image.rot90(image, k=angle)
    mask = tf.image.rot90(mask, k=angle)
    
    return image, mask

# 数据预处理函数
def preprocess_data(image, mask):
    # 调整图像和mask尺寸
    image = tf.image.resize(image, INPUT_SHAPE[:2])
    mask = tf.image.resize(mask, INPUT_SHAPE[:2])
    # 归一化
    image = tf.cast(image, tf.float32) / 255.0
    mask = tf.cast(mask, tf.float32) / 255.0
    return image, mask

# 加载本地数据集
def load_local_dataset(image_dir, mask_dir):
    # 获取所有图像和mask文件路径
    image_paths = sorted(glob.glob(os.path.join(image_dir, '**/*.png'), recursive=True))
    mask_paths = sorted(glob.glob(os.path.join(mask_dir, '**/*.png'), recursive=True))
    
    # 验证文件配对
    if len(image_paths) != len(mask_paths):
        raise ValueError(f"图像和mask数量不匹配: {len(image_paths)}图像 vs {len(mask_paths)}mask")
    
    # 确保文件名对应
    for img_path, mask_path in zip(image_paths, mask_paths):
        img_name = os.path.basename(img_path)
        mask_name = os.path.basename(mask_path)
        # 处理mask文件名中的"mask_"前缀
        if not mask_name.startswith('mask_'):
            raise ValueError(f"掩码文件名格式不正确: {mask_name}")
        base_name = mask_name[5:]  # 去除"mask_"前缀
        if img_name != base_name:
            raise ValueError(f"文件名不匹配: {img_name} vs {mask_name} (期望: {img_name} vs mask_{img_name})")
    
    def load_and_process_image(image_path, mask_path):
        image = tf.io.read_file(image_path)
        image = tf.image.decode_png(image, channels=3)
        mask = tf.io.read_file(mask_path)
        mask = tf.image.decode_png(mask, channels=1)
        return image, mask
    
    dataset = tf.data.Dataset.from_tensor_slices((image_paths, mask_paths))
    dataset = dataset.map(load_and_process_image, num_parallel_calls=tf.data.AUTOTUNE)
    dataset = dataset.map(augment_data, num_parallel_calls=tf.data.AUTOTUNE)
    dataset = dataset.map(preprocess_data, num_parallel_calls=tf.data.AUTOTUNE)
    return dataset

def main():
    # 准备数据
    train_dataset = load_local_dataset('train', 'label')
    test_dataset = load_local_dataset('train', 'label')  # 临时使用相同数据，实际应分开
    
    # 拆分训练/验证集
    dataset_size = len(list(train_dataset))
    train_size = int(0.8 * dataset_size)
    train_data = train_dataset.take(train_size)
    val_data = train_dataset.skip(train_size)
    
    # 批处理和预取
    train_data = train_data.batch(BATCH_SIZE).prefetch(tf.data.AUTOTUNE)
    val_data = val_data.batch(BATCH_SIZE).prefetch(tf.data.AUTOTUNE)
    
    # 构建模型
    model = efficientnet_unet(input_shape=INPUT_SHAPE, num_classes=NUM_CLASSES)
    
    # 编译模型
    model.compile(
        optimizer=tf.keras.optimizers.Adam(LEARNING_RATE),
        loss='binary_crossentropy',
        metrics=['accuracy', tf.keras.metrics.IoU(num_classes=2, target_class_ids=[1])]
    )
    
    # 回调函数
    callbacks = [
        tf.keras.callbacks.ModelCheckpoint(
            MODEL_SAVE_PATH,
            save_best_only=True,
            monitor='val_loss'
        ),
        tf.keras.callbacks.EarlyStopping(
            patience=5,
            monitor='val_loss'
        ),
        tf.keras.callbacks.TensorBoard(log_dir='logs')
    ]
    
    # 训练模型
    history = model.fit(
        train_data,
        epochs=EPOCHS,
        validation_data=val_data,
        callbacks=callbacks
    )
    
    # 保存最终模型
    model.save(MODEL_SAVE_PATH + '_final.h5')

if __name__ == '__main__':
    main()
