import { sql } from 'drizzle-orm';
import { type AnyMySqlColumn, bigint, boolean, char, customType, date, datetime, decimal, float, foreignKey, index, int, json, mysqlEnum, mysqlTable, mysqlView, primaryKey, text, timestamp, unique, varchar } from 'drizzle-orm/mysql-core';

// blob has no drizzle-orm builder.
const blobType = customType<{ data: string }>({ dataType: () => 'blob' });

// enum('todo','in progress','done') has no drizzle-orm builder.
const enum__todo___inType = customType<{ data: string }>({ dataType: () => 'enum(\'todo\',\'in progress\',\'done\')' });

export const audit_log = mysqlTable('audit_log', {
  at: datetime('at'),
  msg: text('msg'), // COLLATE utf8mb4_bin in the database
});

export const categories = mysqlTable('categories', {
  id: int('id').autoincrement().primaryKey(),
  parent_id: int('parent_id').references((): AnyMySqlColumn => categories.id, { onDelete: 'restrict', onUpdate: 'restrict' }),
  slug: varchar('slug', { length: 40 }).notNull(), // COLLATE utf8mb4_bin in the database
}, (t) => [
  unique().on(t.parent_id, t.slug),
]);

export const invites = mysqlTable('invites', {
  id: int('id').autoincrement().primaryKey(),
  email: varchar('email', { length: 255 }).references((): AnyMySqlColumn => users.email, { onDelete: 'set null', onUpdate: 'restrict' }),
}, (t) => [
  index('email').on(t.email),
]);

export const offices = mysqlTable('offices', {
  id: int('id').primaryKey(),
  country: char('country', { length: 2 }).notNull(),
  code: varchar('code', { length: 10 }).notNull(),
}, (t) => [
  foreignKey({ columns: [t.country, t.code], foreignColumns: [regions.country, regions.code] }).onDelete('cascade').onUpdate('cascade'),
  index('country').on(t.country, t.code),
]);

export const order_items = mysqlTable('order items', {
  id: int('id').autoincrement().primaryKey(),
  unit_price: float('unit price'),
  qty: int('qty').notNull(),
  note: varchar('note', { length: 20 }),
  tag: varchar('tag', { length: 20 }).default('at :noon'),
  line_total: float('line total').generatedAlwaysAs(sql`\`unit price\` * \`qty\``, { mode: 'stored' }),
  label: varchar('label', { length: 30 }).generatedAlwaysAs(sql`concat('x',\`qty\`)`, { mode: 'virtual' }),
});

// Drizzle cannot declare this index; add it in a migration:
// CREATE INDEX `posts_recent` ON `posts` (`published_on` DESC, `id`);
export const posts = mysqlTable('posts', {
  id: bigint('id', { mode: 'bigint' }).autoincrement().primaryKey(),
  author_id: int('author_id').notNull().references((): AnyMySqlColumn => users.id, { onDelete: 'restrict', onUpdate: 'restrict' }),
  editor_id: int('editor_id').references((): AnyMySqlColumn => users.id, { onDelete: 'restrict', onUpdate: 'restrict' }),
  title: varchar('title', { length: 200 }).notNull().default('it\'s "new"'),
  status: mysqlEnum('status', ['todo', 'in progress', 'done']).notNull().default('todo'),
  body: blobType('body'),
  score: decimal('score', { precision: 10, scale: 2 }).default('1.50'),
  ratio: float('ratio'),
  published_on: date('published_on'),
}, (t) => [
  index('by_author').on(t.author_id, t.published_on),
  index('editor_id').on(t.editor_id),
  index('posts_title_idx').on(t.title),
]);

export const post_tags = mysqlTable('post_tags', {
  post_id: bigint('post_id', { mode: 'bigint' }).notNull().references((): AnyMySqlColumn => posts.id, { onDelete: 'cascade', onUpdate: 'restrict' }),
  tag_code: varchar('tag_code', { length: 20 }).notNull().references((): AnyMySqlColumn => tags.code, { onDelete: 'restrict', onUpdate: 'restrict' }),
}, (t) => [
  primaryKey({ columns: [t.post_id, t.tag_code] }),
  index('tag_code').on(t.tag_code),
]);

export const regions = mysqlTable('regions', {
  country: char('country', { length: 2 }).notNull(),
  code: varchar('code', { length: 10 }).notNull(),
}, (t) => [
  primaryKey({ columns: [t.country, t.code] }),
]);

export const standings = mysqlTable('standings', {
  season: int('season').notNull(),
  team: int('team').notNull(),
  points: int('points'),
}, (t) => [
  primaryKey({ columns: [t.team, t.season] }),
]);

export const tags = mysqlTable('tags', {
  code: varchar('code', { length: 20 }).primaryKey(),
  label: text('label'),
});

export const users = mysqlTable('users', {
  id: int('id').autoincrement().primaryKey(),
  /**
   * Where receipts go; it's unique.
   * Kept lower case, \ trimmed.
   */
  email: varchar('email', { length: 255 }).notNull().unique(),
  name: text('name'),
  created_at: datetime('created_at', { fsp: 3 }).notNull().default(sql`CURRENT_TIMESTAMP(3)`),
  joined: timestamp('joined').default(sql`CURRENT_TIMESTAMP`).onUpdateNow(),
  active: boolean('active').notNull().default(true),
  settings: json('settings'),
  uid: varchar('uid', { length: 36 }).notNull().default(sql`(uuid())`),
  visits: int('visits', { unsigned: true }).notNull().default(0),
});

export const b_open_posts = mysqlView('b_open_posts', {
  id: bigint('id', { mode: 'bigint' }).notNull(),
  post_title: varchar('post title', { length: 200 }).notNull(),
  status: enum__todo___inType('status').notNull(),
}).as(sql`select \`posts\`.\`id\` AS \`id\`,\`posts\`.\`title\` AS \`post title\`,\`posts\`.\`status\` AS \`status\` from \`posts\` where \`posts\`.\`status\` <> 'done' and \`posts\`.\`title\`  not like '%draft%'`);

export const a_open_titles = mysqlView('a_open_titles', {
  post_title: varchar('post title', { length: 200 }).notNull(),
}).as(sql`select \`b_open_posts\`.\`post title\` AS \`post title\` from \`b_open_posts\``);

// Drizzle cannot declare sequences; create them before the tables:
// CREATE SEQUENCE `order_no` INCREMENT BY 5 MINVALUE 1 MAXVALUE 9223372036854775806 START WITH 1000 CACHE 10 NOCYCLE;

// Drizzle cannot declare triggers; create them in a migration:
// -- The mysql command-line client needs this between DELIMITER // and //.
// CREATE TRIGGER `posts_trim` BEFORE INSERT ON `posts` FOR EACH ROW BEGIN SET NEW.title = TRIM(NEW.title); SET NEW.score = COALESCE(NEW.score, 0); END;
