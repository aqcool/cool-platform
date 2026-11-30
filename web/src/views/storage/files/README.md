# 文件预览功能

## 概述

文件管理模块集成了 `@open-file-viewer` 库，提供统一的文件预览功能，支持 50+ 种文件格式的在线预览。

## 支持的文件格式

### 图片
- **格式**: jpg, jpeg, png, gif, webp, svg, bmp, tiff, heic, heif
- **插件**: `imagePlugin()`
- **特性**: 自适应容器尺寸，支持缩放

### 视频
- **格式**: mp4, webm, mov, m4v, avi, mkv, flv, wmv, m3u8, m2ts
- **插件**: `videoPlugin()`
- **特性**: 内置播放器，支持流媒体

### 音频
- **格式**: mp3, wav, ogg, aac, m4a, flac, opus, mid, wma
- **插件**: `audioPlugin()`
- **特性**: 内置播放器，支持进度控制

### PDF/电子书
- **格式**: pdf, epub, xps, oxps
- **插件**: `pdfPlugin()`
- **依赖**: `pdfjs-dist`
- **特性**: 高质量渲染，支持缩放和翻页

### Office 文档
- **格式**: docx, rtf, odt, xlsx, csv, pptx, odp, wps, et, dps
- **插件**: `officePlugin()`
- **特性**: 在线预览，无需安装 Office

### 文本/代码
- **格式**: txt, md, json, yaml, xml, csv, js, ts, tsx, vue, html, css, py, go, rs, sql, sh
- **插件**: `textPlugin()`
- **特性**: 语法高亮，支持多种编程语言

### 压缩包
- **格式**: zip, rar, 7z, tar, gz, tgz, bz2, xz
- **插件**: `archivePlugin()`
- **特性**: 在线解压预览，支持文件列表

### 邮件
- **格式**: eml, msg, mbox
- **插件**: `emailPlugin()`
- **特性**: 邮件内容预览

### 绘图/白板
- **格式**: drawio, dio, excalidraw, tldraw
- **插件**: `drawingPlugin()`
- **特性**: 矢量图形渲染

### CAD/工程
- **格式**: dxf, dwg, dwf, step, stp, iges, igs, ifc, skp, sldprt, gds, oas, oasis
- **插件**: `cadPlugin()`
- **特性**: 工程图纸预览

### 3D 模型
- **格式**: gltf, glb, obj, stl, fbx, dae, ply, 3mf, usd, usdz
- **插件**: `model3dPlugin()`
- **特性**: 3D 模型渲染，支持旋转和缩放

### GIS
- **格式**: geojson, topojson, kml, kmz, gpx, shp
- **插件**: `gisPlugin()`
- **特性**: 地理信息数据预览

### 资产识别
- **格式**: ttf, woff2, psd, ai, eps, sqlite, wasm, parquet, avro
- **插件**: `assetPlugin()`
- **特性**: 资产文件信息展示

## 使用方式

### 在文件列表中预览

1. **列表视图**: 点击文件行的下拉菜单 → 选择"预览"
2. **网格视图**: 点击文件卡片（文件夹除外）
3. **快捷键**: 双击文件（未来支持）

### 预览对话框功能

- **顶部工具栏**:
  - 文件名显示
  - 下载按钮
  - 全屏切换
  - 关闭按钮

- **预览区域**:
  - 自适应容器尺寸
  - 支持缩放和翻页（PDF）
  - 内置工具栏（图片、PDF）

- **底部状态栏**:
  - 文件类型
  - MIME 类型
  - 加载耗时

## 技术架构

### 组件结构

```
index.vue (文件管理页面)
├── FilePreviewModal.vue (预览对话框)
│   └── FilePreviewViewer.vue (预览器核心)
│       └── OpenFileViewer (@open-file-viewer/vue)
└── useFilePreview.ts (状态管理)
```

### 数据流

```
用户点击预览
  ↓
openPreview(fileId, fileName, mimeType)
  ↓
getDownloadUrl(fileId) → 获取文件 URL
  ↓
FilePreviewModal 打开
  ↓
FilePreviewViewer 加载文件
  ↓
OpenFileViewer 渲染预览内容
```

### URL 缓存策略

- **缓存时长**: 5 分钟
- **缓存键**: 文件 ID
- **缓存清理**: 手动调用 `clearUrlCache()`

## 性能优化

### 已实现

1. **URL 缓存**: 避免重复调用 API
2. **插件按需加载**: 只加载匹配的插件
3. **PDF Worker CDN**: 使用 CDN 加载 PDF worker
4. **懒加载**: 对话框打开时才加载预览器

### 未来优化

1. **预加载**: 鼠标悬停时预加载文件
2. **缩略图**: 为大文件生成缩略图
3. **虚拟滚动**: 支持超大 PDF 文件
4. **WebWorker**: 将文件解析移到 WebWorker

## 错误处理

### 已实现

1. **加载失败**: 显示错误提示和重试按钮
2. **不支持格式**: 提供下载选项
3. **网络错误**: 显示友好提示
4. **超时处理**: API 调用超时提示

### 错误类型

- `FILE_NOT_FOUND`: 文件不存在
- `UNSUPPORTED_FORMAT`: 不支持的文件格式
- `NETWORK_ERROR`: 网络错误
- `PERMISSION_DENIED`: 权限不足

## 注意事项

### PDF 预览

- PDF worker 使用 CDN 加载，需要网络连接
- 大型 PDF 文件可能需要较长加载时间
- 建议文件大小 < 50MB

### Office 文档

- Office 文档预览基于 @open-file-viewer，在浏览器内渲染
- 复杂格式（如宏、VBA）可能无法正确显示
- 如需完整编辑功能，建议下载后用本地软件打开

### 视频预览

- 支持主流视频格式
- 流媒体（m3u8）需要服务器支持 CORS
- 大文件建议使用流式加载

### 压缩包预览

- 仅支持预览文件列表
- 不支持在线解压下载
- 大型压缩包可能加载较慢

## 与现有方案的对比

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| **@open-file-viewer** | 格式丰富、容器内预览、轻量级 | 功能相对简单 | 日常文件预览 |
| **@embedpdf** | PDF 功能强大，支持 OCR | 仅支持 PDF，配置复杂 | PDF 高级功能 |

## 故障排查

### 预览失败

1. 检查文件 URL 是否有效
2. 检查文件格式是否支持
3. 检查网络连接
4. 查看浏览器控制台错误信息

### PDF 无法加载

1. 检查 PDF worker CDN 是否可访问
2. 检查 PDF 文件是否损坏
3. 尝试重新加载

### Office 文档显示异常

1. 检查文档格式是否标准
2. 尝试下载后用本地软件打开

## 更新日志

### v1.0.0 (2026-06-19)

- ✅ 集成 @open-file-viewer 库
- ✅ 支持 50+ 种文件格式预览
- ✅ 添加预览对话框
- ✅ 实现 URL 缓存
- ✅ 添加错误处理和重试机制
- ✅ 支持全屏预览
- ✅ 支持文件下载

## 参考资料

- [Open File Viewer 官网](https://open-file-viewer-workspace.void.app)
- [GitHub 仓库](https://github.com/xushanpei/open-file-viewer)
- [NPM 包](https://www.npmjs.com/package/@open-file-viewer/core)
- [PDF.js 文档](https://mozilla.github.io/pdf.js/)
