# Storage Service Design

This document describes the overall Storage service design in Cool Platform, including tenant isolation, object storage metadata, upload/download flows, file visibility, and durable resource references.

## Design Goals

Storage is a multi-tenant file resource service. It should provide:

- tenant-isolated file and folder management
- direct-to-object-storage upload through presigned URLs
- runtime download URL generation for protected access
- stable resource references for public and tenant assets
- private file access controlled by backend authorization
- consistent frontend contracts for file managers, file choosers, editors, and configuration pages

## Service Boundary

The Storage service owns file metadata, folder hierarchy, object storage access, and per-tenant storage configuration.

It should not own business-specific meaning such as "site logo", "user avatar", "knowledge base cover", or "message attachment". Business modules should reference storage resources using the rules in this document.

## Core Concepts

### File Resource

The `file` table represents both files and folders.

Important fields:

- `id`: stable file or folder ID.
- `tenant_id`: tenant isolation boundary.
- `type`: `file` or `folder`.
- `parent_id`: parent folder ID; `0` means root.
- `level`: hierarchy depth.
- `tree`: folder tree path.
- `name`: display name.
- `ext`: file extension.
- `mime_type`: file MIME type.
- `size`: file size in bytes.
- `bucket`: object storage bucket.
- `object_key`: object key/path in the bucket.
- `sha256`: file content hash for deduplication.
- `status`: upload status.
- `biz_type`: business category.
- `visibility`: access visibility.
- `uploaded_by`: uploader user ID.

Folders do not require `bucket` or `object_key`.

### Tenant Storage Config

Each tenant can have a storage configuration. If no custom configuration exists, the system default storage config is used.

Important fields:

- `tenant_id`
- `endpoint`
- `access_key`
- `secret_key`
- `bucket`
- `region`
- `use_ssl`
- `upload_expire`
- `download_expire`
- `is_custom`

The S3 client should be resolved by tenant ID. Storage configuration changes should invalidate tenant-level S3 client caches.

### Visibility

Files carry a `visibility` value:

- `1`: private. Only the uploader can access unless business rules extend access.
- `2`: tenant. Users in the same tenant can access.
- `3`: public. Intended as a public or externally reusable resource.

Tenant isolation still applies before visibility checks. A public file in one tenant must not become visible as another tenant's file unless the product explicitly introduces cross-tenant sharing.

## Object Identity And Persistent References

The storage database persists object identity, not permanent access URLs.

For S3-compatible storage, the durable object identity is:

```text
bucket + object_key
```

For frontend and business configuration references, the stable URI format is:

```text
s3://bucket/object_key
https://cdn.example.com/path/to/file
```

Use stable references for public and tenant assets. Use file IDs for private files.

Do not persist `download_url` as a durable resource reference.

## Upload Flow

Uploads use direct-to-storage presigned URLs.

Recommended flow:

```text
frontend calls InitiateUpload
backend resolves tenant storage config
backend generates bucket + object_key
backend creates a pending file record
backend returns upload_url + file_id
frontend uploads file bytes to upload_url
frontend calls ConfirmUpload
backend marks file as uploaded
```

Important rules:

- The file record should be created only after the upload URL is successfully generated.
- The object key should include tenant context to aid isolation and operations.
- `ConfirmUpload` should update status and content hash only.
- The upload URL is temporary and must not be stored as a business reference.

## Download And Preview Flow

Downloads and protected previews use temporary URLs.

Recommended flow:

```text
frontend requests GetDownloadUrl or BatchGetDownloadUrls
backend loads file by id under current tenant
backend checks visibility and ownership
backend generates presigned download_url
frontend uses download_url immediately
```

Use `GetDownloadUrl` for one file and `BatchGetDownloadUrls` for selected file groups.

`download_url` is a runtime access result:

- it can expire
- it may include signatures and credentials
- it may become invalid after storage config changes
- it can bypass later permission changes until expiration
- it should not be saved as long-term business data

## Resource Reference Rules

Use this rule of thumb:

```text
public or tenant asset -> stable URI
private file -> file_id
runtime access -> download_url
```

### Public Or Tenant Assets

For assets intended to be reused in tenant configuration or public UI, persist a stable URI.

Examples:

- tenant logo
- brand image
- login page background
- favicon
- public knowledge base cover image
- theme image
- configuration image

Persist values such as:

```text
s3://bucket/object_key
https://cdn.example.com/assets/logo.png
```

Recommended flow:

```text
file table stores tenant_id + bucket + object_key + visibility
FileChooser selects a file record
FileChooser outputs s3://bucket/object_key
business configuration stores the URI
UI preview resolves the URI through buildAccessUrl()
```

### Private Files

For private files, persist file identity instead of access URLs.

Examples:

- private user upload
- private attachment
- access-controlled document
- file requiring audit or per-user permission checks

Persist:

```text
file_id
```

Recommended flow:

```text
business record stores file_id
user requests preview/download
backend validates tenant, user, ownership, visibility, and permission
backend returns temporary download_url
frontend uses download_url immediately
```

## FileChooser Contract

FileChooser should have an explicit output contract based on its usage context.

For public or tenant assets:

```text
input: current tenant file list
selection state: file IDs / file records
output: s3://bucket/object_key
```

For private attachments:

```text
input: current tenant/user permitted file list
selection state: file IDs / file records
output: file_id
```

FileChooser should not persist `download_url` as its durable output.

If preview is required while choosing a file, the component may generate a temporary access URL at runtime. The final saved value should still follow the stable-reference rules above.

## Frontend URL Resolution

Frontend code should keep Storage reference handling in one place:

```text
web/src/composables/useAccessUrl.ts
```

This file is the canonical frontend entry for public or tenant-level storage references.

Recommended function responsibilities:

- `buildStorageUri(file)`: build the durable reference `s3://bucket/object_key` from a Storage `File` or `{ bucket, object_key }`. It returns an empty string for folders or incomplete file records; callers must block confirm/save when the result is empty.
- `buildAccessUrl(value, options)`: convert a stable public/tenant reference into a browser-accessible URL.
- `normalizeUrl(value)`: normalize duplicated slashes in browser URLs.
- `usePreviewPrefix()`: load the configured preview prefix used by `buildAccessUrl()`.

Do not add parallel helpers such as `resolvePreviewUrl`, `getPreviewUrl`, `formatStorageUrl`, or local `s3://` string builders in components. If the reference rule changes, it must change in `useAccessUrl.ts` and this document together.

Supported reference examples:

```text
s3://bucket/object_key
https://example.com/file.png
```

For S3 references, `buildAccessUrl()` can use a configured preview prefix to produce a browser-accessible URL.

For private files, frontend code should request a temporary URL from the backend instead of directly resolving the storage URI. Use the existing API functions in:

```text
web/src/api/storage/v1/file.ts
```

Required API entry points:

- `getDownloadUrl(id, expiresIn?)`
- `batchGetDownloadUrls(ids, expiresIn?)`

Only introduce a `useStorageFileUrls` composable if multiple pages need shared stateful behavior such as download URL caching, batch loading state, or error aggregation. Do not wrap `getDownloadUrl` / `batchGetDownloadUrls` with a stateless duplicate.

## API Surface

The current File service exposes these operations:

- `InitiateUpload`
- `ConfirmUpload`
- `ListFiles`
- `GetFile`
- `UpdateFile`
- `DeleteFile`
- `BatchDeleteFiles`
- `MoveFile`
- `GetDownloadUrl`
- `BatchGetDownloadUrls`
- `CreateFolder`
- `DeleteFolder`
- `MoveFolder`

The API should keep request and response fields in `snake_case` to match project-wide frontend/backend data interaction rules.

## Folder Model

Folders are represented by `File` records with `type = "folder"`.

Folder rules:

- `parent_id = 0` means root.
- `(tenant_id, parent_id, name)` should be unique.
- folder move operations must update `parent_id`, `level`, and `tree` for affected descendants.
- deleting a folder should delete or handle descendants according to product policy.
- folders should not require `object_key`.

## Multi-Tenant Isolation

Every storage query and mutation must run inside tenant context.

Required behavior:

- list files by `tenant_id`
- load file by `tenant_id + id`
- create object keys with tenant context
- resolve S3 client/config by tenant ID
- reject access when a file belongs to another tenant

Do not trust frontend-provided tenant IDs for file access. Use tenant identity from auth context.

## Security Rules

Security checks should happen on the backend.

Required checks:

- current user is authenticated
- file belongs to current tenant
- visibility allows access
- private files are accessible only by uploader or authorized business rules
- download URLs expire
- storage credentials are never exposed except presigned URLs

`download_url` values are still sensitive during their lifetime and should be treated as bearer access URLs.

## Recommended Component Architecture

Storage UI should avoid copying large view templates between File Manager and FileChooser.

Recommended frontend structure:

```text
storage/
  composables/
    useStorageFiles.ts
    useStorageSelection.ts
    useStorageFileUrls.ts  # create only if shared URL caching/state is needed
  components/
    StorageBreadcrumb.vue
    StorageToolbar.vue
    StorageFileList.vue
    StorageFileGrid.vue
    StoragePagination.vue
  views/
    files/index.vue
  FileChooser/
    Chooser.vue
```

The file manager page can compose the shared components with management actions such as delete, move, rename, and batch operations.

The file chooser can compose the same shared components with selection and confirmation behavior only.

## Implementation Guidelines

- Store durable references, not temporary URLs.
- Prefer `BatchGetDownloadUrls` when resolving multiple private files.
- Use `s3://bucket/object_key` for public and tenant-level assets.
- Use `file_id` for private files and access-controlled records.
- Resolve previews at runtime.
- Reuse `useStorageUpload.ts` for upload flow; do not reimplement initiate/confirm upload in components.
- Reuse `useAccessUrl.ts` for stable URI and public access URL construction; do not duplicate string-building logic in FileChooser, Upload, Editor, or config pages.
- Update this README whenever storage-related frontend utility functions are added or their contract changes.
- Keep tenant isolation in backend data queries.
- Keep FileChooser output contract explicit per use case.
- Avoid mixing selection state, preview URL state, and persisted value state.

## Design Summary

The Storage service separates three concerns:

```text
file metadata -> file table
durable business reference -> stable URI or file_id
runtime access -> download_url
```

This keeps storage references durable, tenant isolation explicit, and private access controlled by backend authorization.

---

**更新时间**: 2026-05-17 03:32:31
