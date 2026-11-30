import { defineStore } from 'pinia';
import { decodeJwt } from 'jose';
import { createStorage, storage } from '@/utils/storage';
import {
  ACCESS_TOKEN,
  REFRESH_TOKEN,
  CURRENT_CONFIG,
  CURRENT_LOGIN_CONFIG,
  CURRENT_USER,
} from '@/store/mutation-types';
import { fetchGroupConfig, getPublicLoginConfig } from '@/composables/useCoreConfiguration';
import {
  login as loginApi,
  logout as logoutApi,
  switchTenant as switchTenantApi,
} from '@/api/core/v1/auth';
import { registerTokenSync } from '@/api/shared/alova';
import { authorizeConsole } from '@/router/console-login';
import { getProfile, getAccess } from '@/api/core/v1/account';
import type { Account } from '@/api/types/core/v1/account';
import type { ApiId } from '@/types/api';
import type { AuthLoginResponse, VerificationCodeType } from '@/api/types/core/v1/auth';
import { CONFIG_GROUP_BASIC } from '@/constants/configuration';
const Storage = createStorage({ storage: localStorage });

export interface UserInfoState {
  id: ApiId;
  tenantId: number;
  isSuper: boolean;
  deptName: string;
  roleName: string;
  cityLabel: string;
  permissions: string[];
  username: string;
  realName: string;
  avatar: string;
  balance: number;
  integral: number;
  sex: number;
  qq: string;
  email: string;
  mobile: string;
  birthday: string;
  cityId: number;
  address: string;
  createdAt: string;
  loginCount: number;
  lastLoginAt: string;
  lastLoginIp: string;
  openId: string;
}

export interface ConfigState {
  domain: string;
  version: string;
  wsAddr: string;
  mode: string;
}

export interface LoginConfigState {
  register_enable: number;
  captcha_enable: number;
  captcha_type: number;
  avatar: string;
  role_id: number | null;
  dept_id: number | null;
  post_ids: number[];
  i18n_switch: boolean;
  default_language: string;
  projectName: string;
}

export interface IUserState {
  token: string;
  username: string;
  realName: string;
  avatar: string;
  permissions: string[];
  info: UserInfoState | null;
  config: ConfigState | null;
  loginConfig: LoginConfigState | null;
  // 当前视角的租户ID（平台管理员可切换到其他租户查看）
  currentTenantId: number;
}

export const useUserStore = defineStore('app-member', {
  state: (): IUserState => ({
    token: Storage.get(ACCESS_TOKEN, ''),
    username: '',
    realName: '',
    avatar: '',
    permissions: [],
    info: null,
    config: Storage.get(CURRENT_CONFIG, null),
    loginConfig: Storage.get(CURRENT_LOGIN_CONFIG, null),
    currentTenantId: 0,
  }),
  getters: {
    getToken(): string {
      return this.token;
    },
    getPermissions(): string[] {
      return this.permissions;
    },
    // 获取头像显示文本：若有头像URL则返回URL，否则返回realName的第一个字符
    getAvatarDisplay(): string {
      if (this.avatar && this.avatar.trim() !== '') {
        return this.avatar;
      }
      // 优先使用 realName，其次使用 username
      const name = this.realName || this.username || '';
      return name.charAt(0).toUpperCase();
    },
    // 判断是否需要显示头像图片（有头像URL时返回true）
    hasAvatarImage(): boolean {
      return !!(this.avatar && this.avatar.trim() !== '');
    },
    // 获取当前视角的租户ID
    getCurrentTenantId(): number {
      return this.currentTenantId;
    },
    // 是否为平台超级管理员
    isSuperAdmin(): boolean {
      return Boolean(this.info?.isSuper);
    },
    // 是否为平台管理权限（保留旧 getter 名称兼容既有调用方，改为基于 isSuper 判断）
    isMasterTenant(): boolean {
      return Boolean(this.info?.isSuper);
    },
  },
  actions: {
    setToken(token: string, expiresIn?: number) {
      this.token = token;
      // storage.set 的 expire 单位为秒，默认 12 小时
      const ex = expiresIn && expiresIn > 0 ? expiresIn : 12 * 60 * 60;
      storage.set(ACCESS_TOKEN, token, ex);
    },
    setRefreshToken(token: string, expiresIn?: number) {
      // storage.set 的 expire 单位为秒，Refresh token 默认 7 天
      const ex = expiresIn && expiresIn > 0 ? expiresIn : 7 * 24 * 60 * 60;
      storage.set(REFRESH_TOKEN, token, ex);
    },
    setAvatar(avatar: string) {
      this.avatar = avatar;
    },
    setUsername(username: string) {
      this.username = username;
    },
    setRealName(realName: string) {
      this.realName = realName;
    },
    setPermissions(permissions: string[]) {
      this.permissions = permissions;
    },
    // 重新读取 Core 的动态访问集合，供权限变更后无需重新登录即可收敛页面能力。
    async RefreshAccess() {
      const access = await getAccess();
      this.setPermissions(access.permissions || []);
      return access;
    },
    setUserInfo(info: UserInfoState | null) {
      this.info = info;
    },
    setConfig(config: ConfigState | null) {
      this.config = config;
    },
    setLoginConfig(config: LoginConfigState | null) {
      this.loginConfig = config;
    },
    setCurrentTenantId(tenantId: number) {
      this.currentTenantId = tenantId;
    },
    // 仅平台超管可切换租户：调用后端换票接口获取目标租户作用域的新 Token
    async switchTenant(tenantId: number) {
      if (!this.info?.isSuper) {
        throw new Error('仅平台超级管理员可切换租户');
      }
      const response = await switchTenantApi(tenantId);
      const accessToken = response.access_token || response.accessToken;
      const refreshToken = response.refresh_token || response.refreshToken;
      const rawExpiresIn = response.expires_in ?? response.expiresIn;
      const expiresIn = rawExpiresIn !== undefined ? Number(rawExpiresIn) : undefined;
      if (!accessToken) {
        throw new Error('切换租户失败：未返回有效令牌');
      }
      this.setToken(
        accessToken,
        Number.isFinite(expiresIn) && (expiresIn as number) > 0 ? expiresIn : undefined
      );
      if (refreshToken) {
        this.setRefreshToken(refreshToken);
      }
      this.setCurrentTenantId(tenantId);
      return response;
    },
    // 统一登录
    async login(userInfo: {
      identity: string;
      password?: string;
      session_token?: string;
      captcha_type?: string;
      captcha_key?: string;
      captcha_value?: string;
      verification_code_type?: VerificationCodeType;
      verification_code?: string;
      remember_device?: boolean;
    }) {
      try {
        const response: AuthLoginResponse = await loginApi({
          identity: userInfo.identity,
          password: userInfo.password || '',
          session_token: userInfo.session_token,
          captcha_type: userInfo.captcha_type,
          captcha_key: userInfo.captcha_key,
          captcha_value: userInfo.captcha_value,
          verification_code_type: userInfo.verification_code_type,
          verification_code: userInfo.verification_code,
          remember_device: userInfo.remember_device,
        });

        if (response.status === 'success' && response.access_token) {
          await authorizeConsole(response.access_token);
        }
        return Promise.resolve(response);
      } catch (e) {
        return Promise.reject(e);
      }
    },
    // Account 转换为 UserInfoState
    accountToUserInfoState(account: Account): UserInfoState {
      return {
        id: account.id,
        tenantId: Number(account.tenant_id),
        isSuper: Boolean(account.is_super),
        username: account.username || '',
        realName: account.real_name,
        avatar: account.avatar,
        sex: account.sex,
        email: account.email,
        mobile: account.mobile,
        deptName: '',
        roleName: '',
        cityLabel: '',
        permissions: [],
        balance: 0,
        integral: 0,
        qq: '',
        birthday: '',
        cityId: 0,
        address: '',
        createdAt: account.created_at || '',
        loginCount: 0,
        lastLoginAt: '',
        lastLoginIp: '',
        openId: '',
      };
    },
    // 获取用户信息
    async GetInfo() {
      try {
        const account = await getProfile();
        this.setUserInfo(this.accountToUserInfoState(account));
        this.setUsername(account.username);
        this.setRealName(account.real_name);
        this.setAvatar(account.avatar);
        // Profile 保留账号归属，当前管理视角取自通过网关验证的会话。
        this.setCurrentTenantId(Number(decodeJwt(this.token).tid));

        // 加载用户权限
        try {
          await this.RefreshAccess();
        } catch {
          // 登录初始化保持失败关闭；具体业务页可重新读取动态访问集合并显示真实错误。
          this.setPermissions([]);
        }

        return Promise.resolve(account);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    async GetConfig() {
      try {
        const config = await fetchGroupConfig(CONFIG_GROUP_BASIC);
        const nextConfig: ConfigState = {
          domain: config.basicDomain,
          version: '',
          wsAddr: '',
          mode: '',
        };
        this.setConfig(nextConfig);
        storage.set(CURRENT_CONFIG, nextConfig);
        return Promise.resolve(nextConfig);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    async LoadLoginConfig() {
      try {
        const config = await getPublicLoginConfig();
        this.setLoginConfig(config);
        storage.set(CURRENT_LOGIN_CONFIG, config);
        return Promise.resolve(config);
      } catch (error) {
        return Promise.reject(error);
      }
    },
    // 登出
    async logout() {
      try {
        await logoutApi();
      } catch (error) {
        // 忽略登出错误，继续清理本地状态
      }
      // 清理本地状态
      this.token = '';
      this.setPermissions([]);
      this.setUserInfo(null);
      storage.remove(ACCESS_TOKEN);
      storage.remove(REFRESH_TOKEN);
      storage.remove(CURRENT_USER);
      return Promise.resolve();
    },
  },
});

// Need to be used outside the setup
export function useUserStoreWidthOut() {
  return useUserStore();
}

registerTokenSync((token) => {
  try {
    useUserStoreWidthOut().token = token;
  } catch {
    // Pinia 尚未挂载时忽略，挂载后 state 会直接从 storage 读取最新 token
  }
});
