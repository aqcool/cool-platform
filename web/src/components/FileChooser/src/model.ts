export type Attachment = {
  id: number;
  accountId: number;
  cateId: number;
  drive: string;
  name: string;
  mimeType: string;
  path: string;
  fileUrl: string;
  size: number;
  ext: string;
  md5: string;
  pid: number;
  level: number;
  tree: string;
  status: number;
  createdAt: string;
  updatedAt: string;
  sizeFormat: string;
};

export type FileType = 'image' | 'doc' | 'audio' | 'video' | 'zip' | 'other' | 'default';

export function getFileType(fileType: string): string {
  switch (fileType) {
    case 'image':
      return '图片';
    case 'doc':
      return '文档';
    case 'audio':
      return '音频';
    case 'video':
      return '视频';
    case 'zip':
      return '压缩包';
    case 'other':
    case 'default':
      return '文件';
  }
  return '文件';
}
