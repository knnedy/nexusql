/** SQL kept under a name, in one project. */
export interface SavedQuery {
  id: string;
  projectId: string;
  name: string;
  sql: string;
  createdAt: string;
  updatedAt: string;
}
