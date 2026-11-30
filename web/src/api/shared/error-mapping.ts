/**
 * 前端错误信息脱敏映射
 * 不直接暴露后端错误详情，统一映射为用户友好消息
 */

// 错误码到用户友好消息的映射
const ERROR_MESSAGES: Record<string, string> = {
  // 密码相关
  INVALID_PASSWORD: '密码错误',
  PASSWORD_TOO_SHORT: '密码长度不足',
  PASSWORD_EXPIRED: '密码已过期，请修改密码',
  PASSWORD_LOCKED: '密码错误次数过多，账户已锁定',
  PASSWORD_CHECK_FAILED: '密码验证失败',

  // OTP 相关
  INVALID_OTP: '验证码错误',
  OTP_EXPIRED: '验证码已过期，请重新获取',
  OTP_LOCKED: '验证码错误次数过多，请稍后再试',
  OTP_SEND_COOLDOWN: '验证码发送过于频繁，请稍后再试',
  OTP_RATE_LIMITED: '验证码发送次数过多，请稍后再试',

  // TOTP 相关
  INVALID_TOTP: '动态码错误',
  TOTP_CHECK_FAILED: '动态码验证失败',

  // 备用码相关
  INVALID_BACKUP_CODE: '备用码错误',

  // 账户相关
  ACCOUNT_NOT_FOUND: '账号或密码错误', // 不暴露用户不存在
  ACCOUNT_DISABLED: '账户已禁用',
  ACCOUNT_LOCKED: '账户已锁定，请联系管理员',
  ACCOUNT_EXPIRED: '账户已过期',

  // 会话相关
  SESSION_EXPIRED: '会话已过期，请重新登录',
  SESSION_INVALID: '会话无效，请重新登录',
  SESSION_IDENTITY_MISMATCH: '登录流程异常，请重新开始',

  // 验证相关
  CAPTCHA_REQUIRED: '请完成验证码验证',
  CAPTCHA_FAILED: '验证码验证失败',
  CAPTCHA_EXPIRED: '验证码已过期，请刷新',
  AUTH_CAPTCHA_REQUIRED: '请完成验证码验证',
  AUTH_CAPTCHA_INVALID: '验证码不正确，请重试',
  AUTH_CAPTCHA_EXPIRED: '验证码已过期，请刷新',
  MISSING_CAPTCHA: '请完成验证码验证',

  // 权限相关
  PERMISSION_DENIED: '权限不足',
  ACCESS_DENIED: '访问被拒绝',

  // 请求相关
  RATE_LIMITED: '操作过于频繁，请稍后再试',
  INVALID_REQUEST: '请求参数错误',
  BAD_REQUEST: '请求格式错误',

  // 网络/服务相关
  NETWORK_ERROR: '网络连接失败，请检查网络',
  SERVICE_UNAVAILABLE: '服务暂时不可用，请稍后再试',
  INTERNAL_ERROR: '服务异常，请稍后再试',

  // 登录相关
  INVALID_CREDENTIALS: '账号或密码错误',
  AUTH_REQUIRED: '请先登录',
  AUTH_FAILED: '认证失败',

  // MFA 相关
  MFA_REQUIRED: '需要多因素认证',
  MFA_FAILED: '多因素认证失败',
  MFA_NOT_CONFIGURED: '多因素认证未配置',
};

// 需要保留额外信息的错误码
const ERRORS_WITH_DETAILS: Set<string> = new Set([
  'PASSWORD_LOCKED',
  'OTP_SEND_COOLDOWN',
  'RATE_LIMITED',
]);

// 从错误消息中提取错误码
function extractErrorCode(message: string): string | null {
  // 匹配 [CODE] 格式
  const bracketMatch = message.match(/\[([A-Z_]+)\]/);
  if (bracketMatch) {
    return bracketMatch[1];
  }

  // 匹配 Errors.User.NotFound 格式
  const dotMatch = message.match(/Errors\.[A-Za-z.]+\.([A-Za-z]+)/);
  if (dotMatch) {
    return dotMatch[1].toUpperCase();
  }

  // 匹配直接在消息中的大写错误码
  const codeMatch = message.match(/\b([A-Z]{2,}_?[A-Z]{2,})\b/);
  if (codeMatch) {
    return codeMatch[1];
  }

  return null;
}

// 从错误消息中提取剩余次数信息
function extractRemainingAttempts(message: string): number | null {
  const match = message.match(/还剩\s*(\d+)\s*次/);
  if (match) {
    return parseInt(match[1], 10);
  }
  return null;
}

// 从错误消息中提取剩余时间（分钟）
function extractRemainingMinutes(message: string): number | null {
  const match = message.match(/(\d+)\s*分钟/);
  if (match) {
    return parseInt(match[1], 10);
  }

  const secondsMatch = message.match(/(\d+)\s*秒/);
  if (secondsMatch) {
    return Math.ceil(parseInt(secondsMatch[1], 10) / 60);
  }

  return null;
}

/**
 * 映射后的错误信息
 */
export interface MappedError {
  message: string;
  code: string;
  remainingAttempts?: number;
  remainingMinutes?: number;
  isRateLimited: boolean;
  isLocked: boolean;
}

/**
 * 将后端错误映射为用户友好的前端错误信息
 */
export function mapError(error: unknown): MappedError {
  // 默认响应
  const defaultResponse: MappedError = {
    message: '操作失败，请重试',
    code: 'UNKNOWN',
    isRateLimited: false,
    isLocked: false,
  };

  if (!error) {
    return defaultResponse;
  }

  // 处理 Error 对象
  let errorMessage = '';
  let errorCode = '';

  if (error instanceof Error) {
    errorMessage = error.message;
    const directCode = (error as any).reason || (error as any).code;
    if (typeof directCode === 'string') {
      errorCode = directCode;
    }

    // 尝试从 axios/alova 响应中提取错误信息
    const axiosError = error as any;
    if (axiosError.response?.data) {
      const data = axiosError.response.data;
      if (typeof data === 'string') {
        errorMessage = data;
      } else if (data.message) {
        errorMessage = data.message;
      }
      if (data.code) {
        errorCode = data.code;
      }
    }
  } else if (typeof error === 'string') {
    errorMessage = error;
  }

  // 提取错误码
  const extractedCode = extractErrorCode(errorMessage);
  const code = errorCode || extractedCode || 'UNKNOWN';

  // 获取用户友好消息
  let mappedMessage = ERROR_MESSAGES[code];

  // 如果没有映射，检查是否包含特定关键词
  if (!mappedMessage) {
    const lowerMessage = errorMessage.toLowerCase();
    if (lowerMessage.includes('password')) {
      mappedMessage = ERROR_MESSAGES['INVALID_PASSWORD'];
    } else if (lowerMessage.includes('otp') || lowerMessage.includes('验证码')) {
      mappedMessage = ERROR_MESSAGES['INVALID_OTP'];
    } else if (lowerMessage.includes('rate') || lowerMessage.includes('频率') || lowerMessage.includes('频繁')) {
      mappedMessage = ERROR_MESSAGES['RATE_LIMITED'];
    } else if (lowerMessage.includes('locked') || lowerMessage.includes('锁定')) {
      mappedMessage = ERROR_MESSAGES['ACCOUNT_LOCKED'];
    } else {
      // 使用默认消息，不暴露系统细节
      mappedMessage = defaultResponse.message;
    }
  }

  const result: MappedError = {
    message: mappedMessage,
    code,
    isRateLimited: ['RATE_LIMITED', 'OTP_RATE_LIMITED', 'OTP_SEND_COOLDOWN'].includes(code),
    isLocked: ['PASSWORD_LOCKED', 'ACCOUNT_LOCKED', 'OTP_LOCKED'].includes(code),
  };

  // 提取额外信息
  if (ERRORS_WITH_DETAILS.has(code)) {
    const remaining = extractRemainingAttempts(errorMessage);
    if (remaining !== null) {
      result.remainingAttempts = remaining;
    }

    const minutes = extractRemainingMinutes(errorMessage);
    if (minutes !== null) {
      result.remainingMinutes = minutes;
    }
  }

  return result;
}

/**
 * 获取错误消息（简单版本，只返回字符串）
 */
export function getErrorMessage(error: unknown): string {
  return mapError(error).message;
}
