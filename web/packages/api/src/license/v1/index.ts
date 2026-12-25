import { licenseAlova } from '../../shared/alova';
import type {
  CreateProductRequest,
  DeleteProductResponse,
  ImportProductKeyRequest,
  ListProductsRequest,
  ListProductsResponse,
  Product,
  UpdateProductRequest,
} from '../../types/license/v1/product';
import type {
  CreatePlanRequest,
  DeletePlanResponse,
  ListPlansRequest,
  ListPlansResponse,
  Plan,
  UpdatePlanRequest,
} from '../../types/license/v1/plan';
import type {
  ExportLicenseFileRequest,
  ExportLicenseFileResponse,
  GetDashboardResponse,
  IssueLicenseRequest,
  IssueLicenseResponse,
  License,
  ListCustomerStatsRequest,
  ListCustomerStatsResponse,
  ListLicensesRequest,
  ListLicensesResponse,
  ListUserStatsResponse,
  RenewLicenseRequest,
  UpdateLicenseStatusRequest,
  UserLicenseStat,
} from '../../types/license/v1/license';
import type {
  ListAuditLogsRequest,
  ListAuditLogsResponse,
} from '../../types/license/v1/audit';
import type {
  AdminDeactivateMachineResponse,
  ListMachinesRequest,
  ListMachinesResponse,
  Machine,
} from '../../types/license/v1/machine';

export type {
  Product,
  Plan,
  License,
  Machine,
  GetDashboardResponse,
  ExportLicenseFileResponse,
  ListLicensesResponse,
  ListCustomerStatsResponse,
  ListUserStatsResponse,
  UserLicenseStat,
  ListAuditLogsResponse,
  ListMachinesResponse,
};

// === Dashboard ===
export function getLicenseDashboard() {
  return licenseAlova.Get<GetDashboardResponse>('/license/v1/dashboard', {
    cacheFor: null,
  });
}

// === Products ===
export function listProducts(params: Partial<ListProductsRequest> = {}) {
  return licenseAlova.Get<ListProductsResponse>('/license/v1/products', {
    params,
    cacheFor: null,
  });
}

export function getProduct(id: string) {
  return licenseAlova.Get<Product>(`/license/v1/products/${id}`, {
    cacheFor: null,
  });
}

export function createProduct(data: Partial<CreateProductRequest>) {
  return licenseAlova.Post<Product>('/license/v1/products', data);
}

export function updateProduct(id: string, data: Partial<UpdateProductRequest>) {
  return licenseAlova.Put<Product>(`/license/v1/products/${id}`, data);
}

export function deleteProduct(id: string) {
  return licenseAlova.Delete<DeleteProductResponse>(`/license/v1/products/${id}`);
}

export function importProductKey(id: string, data: Partial<ImportProductKeyRequest>) {
  return licenseAlova.Post<Product>(`/license/v1/products/${id}/key`, data);
}

// === Plans ===
export function listPlans(params: Partial<ListPlansRequest> = {}) {
  return licenseAlova.Get<ListPlansResponse>('/license/v1/plans', {
    params,
    cacheFor: null,
  });
}

export function createPlan(data: Partial<CreatePlanRequest>) {
  return licenseAlova.Post<Plan>('/license/v1/plans', data);
}

export function updatePlan(id: string, data: Partial<UpdatePlanRequest>) {
  return licenseAlova.Put<Plan>(`/license/v1/plans/${id}`, data);
}

export function deletePlan(id: string) {
  return licenseAlova.Delete<DeletePlanResponse>(`/license/v1/plans/${id}`);
}

// === Licenses ===
export function listLicenses(params: Partial<ListLicensesRequest> = {}) {
  return licenseAlova.Get<ListLicensesResponse>('/license/v1/licenses', {
    params,
    cacheFor: null,
  });
}

export function getLicense(id: string) {
  return licenseAlova.Get<License>(`/license/v1/licenses/${id}`, {
    cacheFor: null,
  });
}

export function issueLicense(data: Partial<IssueLicenseRequest>) {
  return licenseAlova.Post<IssueLicenseResponse>('/license/v1/licenses/issue', data);
}

export function renewLicense(id: string, data: Partial<RenewLicenseRequest>) {
  return licenseAlova.Post<License>(`/license/v1/licenses/${id}/renew`, data);
}

export function updateLicenseStatus(id: string, data: Partial<UpdateLicenseStatusRequest>) {
  return licenseAlova.Post<License>(`/license/v1/licenses/${id}/status`, data);
}

export function exportLicenseFile(id: string, data: Partial<ExportLicenseFileRequest> = {}) {
  return licenseAlova.Post<ExportLicenseFileResponse>(`/license/v1/licenses/${id}/export`, data);
}

export function listCustomerStats(params: Partial<ListCustomerStatsRequest> = {}) {
  return licenseAlova.Get<ListCustomerStatsResponse>('/license/v1/customers', {
    params,
    cacheFor: null,
  });
}

export function listUserLicenseStats() {
  return licenseAlova.Get<ListUserStatsResponse>('/license/v1/users/stats', {
    cacheFor: null,
  });
}

// === Machines ===
export function listMachines(params: Partial<ListMachinesRequest> = {}) {
  return licenseAlova.Get<ListMachinesResponse>('/license/v1/machines', {
    params,
    cacheFor: null,
  });
}

export function adminDeactivateMachine(id: string) {
  return licenseAlova.Post<AdminDeactivateMachineResponse>(`/license/v1/machines/${id}/deactivate`, {});
}

// === Audit Logs ===
export function listLicenseAuditLogs(params: Partial<ListAuditLogsRequest> = {}) {
  return licenseAlova.Get<ListAuditLogsResponse>('/license/v1/audit-logs', {
    params,
    cacheFor: null,
  });
}
