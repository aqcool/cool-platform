/**
 * 坐标处理工具
 * 用于处理不同 OCR/解析后端返回的坐标体系，统一转换为 CSS 百分比定位
 */

export interface NormalizedBBox {
  left: string;
  top: string;
  width: string;
  height: string;
}

export interface BBoxInput {
  bbox: number[]; // [x0, y0, x1, y1] or [x, y, w, h]
  pageWidth: number;
  pageHeight: number;
  origin?: 'top-left' | 'bottom-left'; // 坐标原点
}

/**
 * 将坐标转换为 CSS 百分比样式
 * 默认假设 bbox 为 [x0, y0, x1, y1] (左上角 x, 左上角 y, 右下角 x, 右下角 y)
 * 如果是 [x, y, w, h] 需要单独处理
 */
export function normalizeBBox(
  bbox: number[],
  pageWidth: number,
  pageHeight: number,
  origin: 'top-left' | 'bottom-left' = 'top-left'
): NormalizedBBox {
  if (!bbox || bbox.length < 4 || pageWidth <= 0 || pageHeight <= 0) {
    return { left: '0%', top: '0%', width: '0%', height: '0%' };
  }

  const [x0, y0, x1, y1] = bbox;

  // 计算相对位置
  const left = x0 / pageWidth;
  let top = y0 / pageHeight;
  const width = (x1 - x0) / pageWidth;
  let height = (y1 - y0) / pageHeight;

  // 如果原点在左下角（如 PDF 坐标系），需要翻转 Y 轴
  if (origin === 'bottom-left') {
    // 在 bottom-left 模式下，y0 通常是底部坐标，y1 是顶部坐标（或者相反，取决于具体定义）
    // PDF: y 轴向上。y0 是下边界，y1 是上边界。
    // 转换到 CSS top (y 轴向下):
    // css_top = (pageHeight - y1) / pageHeight
    // 假设 bbox 是 [x_min, y_min, x_max, y_max] in PDF coordinates
    // css_top 对应的是 PDF 的 y_max (因为它是页面的上方)

    // 简单处理：先转为 top-left 坐标系下的 y
    // PDF y=0 is bottom. CSS y=0 is top.
    // y_css = H - y_pdf

    const css_y0 = pageHeight - y1; // Top edge in CSS
    const css_y1 = pageHeight - y0; // Bottom edge in CSS

    top = css_y0 / pageHeight;
    height = (css_y1 - css_y0) / pageHeight;
  }

  // 限制在 0-100% 范围内
  return {
    left: `${Math.max(0, Math.min(100, left * 100))}%`,
    top: `${Math.max(0, Math.min(100, top * 100))}%`,
    width: `${Math.max(0, Math.min(100, width * 100))}%`,
    height: `${Math.max(0, Math.min(100, height * 100))}%`,
  };
}

/**
 * 适配 MinerU / PaddleOCR 等不同格式
 * @param backend 解析后端类型
 */
export function adaptBBox(
  bbox: number[],
  pageWidth: number,
  pageHeight: number,
  backend: 'mineru' | 'paddle' | 'general' = 'general'
): NormalizedBBox {
  if (backend === 'mineru') {
    // MinerU coordinate system for PDF (High DPI to 72 DPI)
    // X-axis: 0.6 scale factor
    // Y-axis: 0.84 scale factor
    const scaleX = 0.6;
    const scaleY = 0.84;

    const scaledBBox = [bbox[0] * scaleX, bbox[1] * scaleY, bbox[2] * scaleX, bbox[3] * scaleY];

    return normalizeBBox(scaledBBox, pageWidth, pageHeight, 'top-left');
  }

  if (backend === 'mineru-image') {
    // MinerU coordinate system for Image
    // Calibration History:
    // ...
    // 750.05: Significantly Top (Y too small).
    // The previous feedback of 750 being "Bottom" might have been misinterpreted or context specific.
    // Based on "Significantly Top" for the second block, we need to INCREASE ScaleY -> DECREASE BaseHeight.
    // Trying a larger jump to 720.

    const ocrBaseWidth = 1000;
    const ocrBaseHeight = 720;

    const scaleX = pageWidth / ocrBaseWidth;
    const scaleY = pageHeight / ocrBaseHeight;

    const scaledBBox = [bbox[0] * scaleX, bbox[1] * scaleY, bbox[2] * scaleX, bbox[3] * scaleY];

    return normalizeBBox(scaledBBox, pageWidth, pageHeight, 'top-left');
  }

  if (backend === 'paddleocrvl' || backend === 'paddle') {
    // PaddleOCR coordinates scaling.
    // User explicitly requested 0.5 for both X and Y.
    // This assumes ~144 DPI (2x standard PDF 72 DPI).
    const scaleX = 0.5;
    const scaleY = 0.5;

    const scaledBBox = [bbox[0] * scaleX, bbox[1] * scaleY, bbox[2] * scaleX, bbox[3] * scaleY];

    return normalizeBBox(scaledBBox, pageWidth, pageHeight, 'top-left');
  }

  // General handling
  return normalizeBBox(bbox, pageWidth, pageHeight, 'top-left');
}
