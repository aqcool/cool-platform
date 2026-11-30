/**
 * Folder types for project organization
 */

export interface ProjectFolder {
  id: string | number;
  name: string;
  parent_id?: string | number;
  child_count?: number;
  created_at?: string;
  updated_at?: string;
}

export interface FolderTreeNode extends ProjectFolder {
  children?: FolderTreeNode[];
}
