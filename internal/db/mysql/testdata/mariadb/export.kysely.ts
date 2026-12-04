import type { ColumnType, Generated, GeneratedAlways } from 'kysely';

export type Numeric = ColumnType<string, number | string, number | string>;

export type Timestamp = ColumnType<Date, Date | string, Date | string>;

export type Json = ColumnType<JsonValue, string, string>;

export type JsonArray = JsonValue[];
export type JsonObject = { [x: string]: JsonValue | undefined };
export type JsonPrimitive = boolean | number | string | null;
export type JsonValue = JsonArray | JsonObject | JsonPrimitive;

export type PostsStatus = 'todo' | 'in progress' | 'done';

export interface AuditLog {
  at: Timestamp | null;
  msg: string | null;
}

export interface Categories {
  id: Generated<number>;
  parent_id: number | null;
  slug: string;
}

export interface Invites {
  id: Generated<number>;
  email: string | null;
}

export interface Offices {
  id: number;
  country: string;
  code: string;
}

export interface OrderItems {
  id: Generated<number>;
  'unit price': number | null;
  qty: number;
  note: string | null;
  tag: Generated<string | null>;
  'line total': GeneratedAlways<number | null>;
  label: GeneratedAlways<string | null>;
}

export interface Posts {
  id: Generated<number>;
  author_id: number;
  editor_id: number | null;
  title: Generated<string>;
  status: Generated<PostsStatus>;
  body: Buffer | null;
  score: Generated<Numeric | null>;
  ratio: number | null;
  published_on: Timestamp | null;
}

export interface PostTags {
  post_id: number;
  tag_code: string;
}

export interface Regions {
  country: string;
  code: string;
}

export interface Standings {
  season: number;
  team: number;
  points: number | null;
}

export interface Tags {
  code: string;
  label: string | null;
}

export interface Users {
  id: Generated<number>;
  /**
   * Where receipts go; it's unique.
   * Kept lower case, \ trimmed.
   */
  email: string;
  name: string | null;
  created_at: Generated<Timestamp>;
  joined: Generated<Timestamp | null>;
  active: Generated<number>;
  settings: Json | null;
  uid: Generated<string>;
  visits: Generated<number>;
}

export interface BOpenPosts {
  id: number;
  'post title': string;
  status: string;
}

export interface AOpenTitles {
  'post title': string;
}

export interface DB {
  audit_log: AuditLog;
  categories: Categories;
  invites: Invites;
  offices: Offices;
  'order items': OrderItems;
  posts: Posts;
  post_tags: PostTags;
  regions: Regions;
  standings: Standings;
  tags: Tags;
  users: Users;
  b_open_posts: BOpenPosts;
  a_open_titles: AOpenTitles;
}
