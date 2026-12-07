import { defineStore } from 'pinia';
import { decodeJwt } from 'jose';
import { createStorage, storage } from '../../utils/storage';
import {
  ACCESS_TOKEN,
  REFRESH_TOKEN,
  CURRENT_CONFIG,
  CURRENT_LOGIN_CONFIG,
  CURRENT_USER,
} from '../mutation-types';
import { fetchGroupConfig, getPublicLoginConfig } from '../../composables/useCoreConfiguration';
import {
  login as loginApi,
  logout as logoutApi,
  switchTenant as switchTenantApi,
} from '@cool/api/polaris/v1/auth';
import { registerTokenSync } from '@cool/api/shared/alova';
import { getProfile, getAccess } from '@cool/api/polaris/v1/account';
import type { Account } from '@cool/api/types/polaris/v1/account';
import type { ApiId } from '@cool/api/common-types';
import type { AuthLoginResponse, VerificationCodeType } from '@cool/api/types/polaris/v1/auth';
import type { LoginConfig } from '@cool/api/polaris/v1/configuration-schema';
import { CONFIG_GROUP_BASIC } from '@cool/api/constants/configuration';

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

export type LoginConfigState = LoginConfig;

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
    getAvatarDisplay(): string {
      if (this.avatar && this.avatar.trim() !== '') {
        return this.avatar;
      }
      const name = this.realName || this.username || '';
      return name.charAt(0).toUpperCase();
    },
    hasAvatarImage(): boolean {
      return !!(this.avatar && this.avatar.trim() !== '');
    },
    getCurrentTenantId(): number {
      return this.currentTenantId;
    },
    isSuperAdmin(): boolean {
      return Boolean(this.info?.isSuper);
    },
    isMasterTenant(): boolean {
      return Boolean(this.info?.isSuper);
    },
  },
  actions: {
    setToken(token: string, expiresIn?: number) {
      this.token = token;
      const ex = expiresIn && expiresIn > 0 ? expiresIn : 12 * 60 * 60;
      storage.set(ACCESS_TOKEN, token, ex);
    },
    setRefreshToken(token: string, expiresIn?: number) {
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
    async login(
      userInfo: {
        identity: string;
        password?: string;
        session_token?: string;
        captcha_type?: string;
        captcha_key?: string;
        captcha_value?: string;
        verification_code_type?: VerificationCodeType;
        verification_code?: string;
        remember_device?: boolean;
      },
      onAuthorized?: (accessToken: string) => Promise<void>
    ) {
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

      if (response.status === 'success' && response.access_token && onAuthorized) {
        await onAuthorized(response.access_token);
      }
      return response;
    },
    accountToUserInfoState(account: Account): UserInfoState {
      return {
        id: account.id,
        tenantId: Number(account.tenant_id),
        isSuper: Boolean(account.is_super),
        username: account.username || '',
        realName: account.real_name,
        avatar: account.avatar,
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
    async GetInfo() {
      const account = await getProfile();
      this.setUserInfo(this.accountToUserInfoState(account));
      this.setUsername(account.username);
      this.setRealName(account.real_name);
      this.setAvatar(account.avatar);
      this.setCurrentTenantId(Number(decodeJwt(this.token).tid));

      try {
        await this.RefreshAccess();
      } catch {
        this.setPermissions([]);
      }

      return account;
    },
    async GetConfig() {
      const config = await fetchGroupConfig(CONFIG_GROUP_BASIC);
      const nextConfig: ConfigState = {
        domain: config.basicDomain,
        version: '',
        wsAddr: '',
        mode: '',
      };
      this.setConfig(nextConfig);
      storage.set(CURRENT_CONFIG, nextConfig);
      return nextConfig;
    },
    async LoadLoginConfig() {
      const config = await getPublicLoginConfig();
      this.setLoginConfig(config);
      storage.set(CURRENT_LOGIN_CONFIG, config);
      return config;
    },
    async logout() {
      try {
        await logoutApi();
      } catch {
        // 忽略登出错误，继续清理本地状态
      }
      this.token = '';
      this.setPermissions([]);
      this.setUserInfo(null);
      storage.remove(ACCESS_TOKEN);
      storage.remove(REFRESH_TOKEN);
      storage.remove(CURRENT_USER);
    },
  },
});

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
