export default {
  upload: {
    //图片上传类型
    imageType: ['image/png', 'image/jpg', 'image/jpeg', 'image/gif', 'image/svg+xml', 'image/webp'],
    //文件上传类型
    fileType: [
      // 图片
      'image/png',
      'image/jpg',
      'image/jpeg',
      'image/gif',
      'image/svg+xml',
      'image/webp',
      // 文档
      'application/msword',
      'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
      'application/vnd.ms-excel',
      'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      'application/vnd.ms-powerpoint',
      'application/vnd.openxmlformats-officedocument.presentationml.presentation',
      // 音频
      'audio/mpeg',
      'audio/midi',
      // 视频
      'audio/mp4',
      'video/webm',
      'video/x-flv',
    ],
  },
};
