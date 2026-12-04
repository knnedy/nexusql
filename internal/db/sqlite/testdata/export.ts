import { sql } from 'drizzle-orm';
import { type AnySQLiteColumn, blob, foreignKey, index, integer, numeric, primaryKey, real, sqliteTable, sqliteView, text, unique } from 'drizzle-orm/sqlite-core';

export const audit_log = sqliteTable('audit_log', {
  at: text('at'),
  msg: text('msg'),
});

export const categories = sqliteTable('categories', {
  id: integer('id').primaryKey(),
  parent_id: integer('parent_id').references((): AnySQLiteColumn => categories.id),
  slug: text('slug').notNull(), // COLLATE NOCASE in the database
}, (t) => [
  unique().on(t.parent_id, t.slug),
]);

export const invites = sqliteTable('invites', {
  id: integer('id').primaryKey({ autoIncrement: true }),
  email: text('email').references((): AnySQLiteColumn => users.email, { onDelete: 'set null' }),
});

export const offices = sqliteTable('offices', {
  id: integer('id').primaryKey(),
  country: text('country').notNull(),
  code: text('code').notNull(),
}, (t) => [
  foreignKey({ columns: [t.country, t.code], foreignColumns: [regions.country, regions.code] }).onDelete('cascade').onUpdate('cascade'),
]);

export const order_items = sqliteTable('order items', {
  id: integer('id').primaryKey(),
  unit_price: real('unit price'),
  qty: integer('qty').notNull(),
  tag: text('tag').default('at :noon'),
  line_total: real('line total').generatedAlwaysAs(sql`"unit price" * qty`, { mode: 'stored' }),
  label: text('label').generatedAlwaysAs(sql`':x' ||
						qty`, { mode: 'virtual' }),
});

export const post_tags = sqliteTable('post_tags', {
  post_id: integer('post_id').notNull().references((): AnySQLiteColumn => posts.id, { onDelete: 'cascade' }),
  tag_code: text('tag_code').notNull().references((): AnySQLiteColumn => tags.code),
}, (t) => [
  primaryKey({ columns: [t.post_id, t.tag_code] }),
]);

// Drizzle cannot declare these indexes; add them in a migration:
// CREATE UNIQUE INDEX "posts_live_title" ON "posts" ("title") WHERE stamp IS NOT NULL;
// CREATE INDEX "posts_recent" ON "posts" ("stamp" DESC, "id");
// CREATE UNIQUE INDEX "posts_title_lower" ON "posts" ((lower(title)));
export const posts = sqliteTable('posts', {
  id: integer('id').primaryKey(),
  author_id: integer('author_id').notNull().references((): AnySQLiteColumn => users.id),
  editor_id: integer('editor_id').references((): AnySQLiteColumn => users.id),
  title: text('title').notNull().default('it\'s "new"'),
  status: text('status', { enum: ['todo', 'in progress', 'done'] }).notNull().default('todo'),
  body: blob('body'),
  score: numeric('score').default('1.50'),
  ratio: real('ratio'),
  stamp: text('stamp').default(sql`(datetime('now'))`),
}, (t) => [
  index('by_author').on(t.author_id, t.stamp),
  index('posts_title_idx').on(t.title),
]);

export const regions = sqliteTable('regions', {
  country: text('country'),
  code: text('code'),
}, (t) => [
  primaryKey({ columns: [t.country, t.code] }),
]);

export const standings = sqliteTable('standings', {
  season: integer('season').notNull(),
  team: integer('team').notNull(),
  points: integer('points'),
}, (t) => [
  primaryKey({ columns: [t.team, t.season] }),
]);

export const tags = sqliteTable('tags', {
  code: text('code').primaryKey(),
  label: text('label'),
});

export const users = sqliteTable('users', {
  id: integer('id').primaryKey(),
  email: text('email').notNull().unique(),
  name: text('name'),
  created_at: text('created_at').notNull().default(sql`CURRENT_TIMESTAMP`),
  joined: text('joined').default(sql`CURRENT_TIMESTAMP`),
  active: integer('active', { mode: 'boolean' }).notNull().default(true),
  settings: text('settings', { mode: 'json' }),
  visits: integer('visits').notNull().default(0),
});

export const b_open_posts = sqliteView('b_open_posts', {
  id: integer('id'),
  post_title: text('post title'),
  status: text('status'),
}).as(sql`SELECT id, title AS "post title", status FROM posts WHERE status <> 'done' AND title NOT LIKE '%draft%'`);

export const a_open_titles = sqliteView('a_open_titles', {
  post_title: text('post title'),
}).as(sql`SELECT "post title" FROM b_open_posts`);

// Drizzle cannot declare triggers; create them in a migration:
// CREATE TRIGGER posts_trim AFTER INSERT ON posts BEGIN UPDATE posts SET title = trim(title) WHERE id = NEW.id; END;
