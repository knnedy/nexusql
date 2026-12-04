import { Check, Column, Entity, Index, JoinColumn, ManyToOne, OneToMany, PrimaryColumn, PrimaryGeneratedColumn, type Relation, Unique, ViewColumn, ViewEntity } from 'typeorm';

export type PostsStatus = 'todo' | 'in progress' | 'done';

// audit_log has no primary key, which every TypeORM entity needs.

@Entity({ name: 'categories' })
@Unique(['parent_id', 'slug'])
export class Categories {
  @PrimaryGeneratedColumn('increment', { type: 'int' })
  id!: number;

  @Column({ type: 'int', nullable: true })
  parent_id!: number | null;

  @Column({ type: 'varchar', length: 40, collation: 'utf8mb4_bin' })
  slug!: string;

  @ManyToOne(() => Categories, (t) => t.categories_parent, { onDelete: 'RESTRICT', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'parent_id', referencedColumnName: 'id', foreignKeyConstraintName: 'categories_ibfk_1' })
  parent!: Relation<Categories> | null;

  @OneToMany(() => Categories, (t) => t.parent)
  categories_parent!: Categories[];
}

@Entity({ name: 'invites' })
@Index('email', ['email'])
export class Invites {
  @PrimaryGeneratedColumn('increment', { type: 'int' })
  id!: number;

  @Column({ type: 'varchar', length: 255, nullable: true })
  email!: string | null;

  @ManyToOne(() => Users, (t) => t.invites, { onDelete: 'SET NULL', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'email', referencedColumnName: 'email', foreignKeyConstraintName: 'invites_ibfk_1' })
  users!: Relation<Users> | null;
}

@Entity({ name: 'offices' })
@Index('country', ['country', 'code'])
export class Offices {
  @PrimaryColumn({ type: 'int' })
  id!: number;

  @Column({ type: 'char', length: 2 })
  country!: string;

  @Column({ type: 'varchar', length: 10 })
  code!: string;

  @ManyToOne(() => Regions, (t) => t.offices, { onDelete: 'CASCADE', onUpdate: 'CASCADE' })
  @JoinColumn([{ name: 'country', referencedColumnName: 'country', foreignKeyConstraintName: 'offices_ibfk_1' }, { name: 'code', referencedColumnName: 'code', foreignKeyConstraintName: 'offices_ibfk_1' }])
  regions!: Relation<Regions>;
}

@Entity({ name: 'order items' })
@Check('note_set', '`note` <> \'it\\\'s\'')
@Check('qty', '`qty` > 0')
@Check('tag_set', '`tag` <> \':x\'')
export class OrderItems {
  @PrimaryGeneratedColumn('increment', { type: 'int' })
  id!: number;

  @Column({ name: 'unit price', type: 'float', nullable: true })
  unit_price!: number | null;

  @Column({ type: 'int' })
  qty!: number;

  @Column({ type: 'varchar', length: 20, nullable: true })
  note!: string | null;

  @Column({ type: 'varchar', length: 20, nullable: true, default: 'at :noon' })
  tag!: string | null;

  @Column({ name: 'line total', type: 'float', nullable: true, generatedType: 'STORED', asExpression: '`unit price` * `qty`' })
  line_total!: number | null;

  @Column({ type: 'varchar', length: 30, nullable: true, generatedType: 'VIRTUAL', asExpression: 'concat(\'x\',`qty`)' })
  label!: string | null;
}

// TypeORM cannot declare this index; add it in a migration:
// CREATE INDEX `posts_recent` ON `posts` (`published_on` DESC, `id`);
@Entity({ name: 'posts' })
@Index('by_author', ['author_id', 'published_on'])
@Index('editor_id', ['editor_id'])
@Index('posts_title_idx', ['title'])
export class Posts {
  @PrimaryGeneratedColumn('increment', { type: 'bigint' })
  id!: string;

  @Column({ type: 'int' })
  author_id!: number;

  @Column({ type: 'int', nullable: true })
  editor_id!: number | null;

  @Column({ type: 'varchar', length: 200, default: () => '\'it\'\'s "new"\'' })
  title!: string;

  @Column({ type: 'enum', enum: ['todo', 'in progress', 'done'], default: 'todo' })
  status!: PostsStatus;

  @Column({ type: 'blob', nullable: true })
  body!: Buffer | null;

  @Column({ type: 'decimal', precision: 10, scale: 2, nullable: true, default: '1.50' })
  score!: string | null;

  @Column({ type: 'float', nullable: true })
  ratio!: number | null;

  @Column({ type: 'date', nullable: true })
  published_on!: string | null;

  @ManyToOne(() => Users, (t) => t.posts_author, { onDelete: 'RESTRICT', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'author_id', referencedColumnName: 'id', foreignKeyConstraintName: 'posts_ibfk_1' })
  author!: Relation<Users>;

  @ManyToOne(() => Users, (t) => t.posts_editor, { onDelete: 'RESTRICT', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'editor_id', referencedColumnName: 'id', foreignKeyConstraintName: 'posts_ibfk_2' })
  editor!: Relation<Users> | null;

  @OneToMany(() => PostTags, (t) => t.post)
  post_tags!: PostTags[];
}

@Entity({ name: 'post_tags' })
@Index('tag_code', ['tag_code'])
export class PostTags {
  @PrimaryColumn({ type: 'bigint' })
  post_id!: string;

  @PrimaryColumn({ type: 'varchar', length: 20 })
  tag_code!: string;

  @ManyToOne(() => Posts, (t) => t.post_tags, { onDelete: 'CASCADE', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'post_id', referencedColumnName: 'id', foreignKeyConstraintName: 'post_tags_ibfk_1' })
  post!: Relation<Posts>;

  @ManyToOne(() => Tags, (t) => t.post_tags, { onDelete: 'RESTRICT', onUpdate: 'RESTRICT' })
  @JoinColumn({ name: 'tag_code', referencedColumnName: 'code', foreignKeyConstraintName: 'post_tags_ibfk_2' })
  tags!: Relation<Tags>;
}

@Entity({ name: 'regions' })
export class Regions {
  @PrimaryColumn({ type: 'char', length: 2 })
  country!: string;

  @PrimaryColumn({ type: 'varchar', length: 10 })
  code!: string;

  @OneToMany(() => Offices, (t) => t.regions)
  offices!: Offices[];
}

// The database's primary key is (`team`, `season`); TypeORM writes key columns in column order.
@Entity({ name: 'standings' })
export class Standings {
  @PrimaryColumn({ type: 'int' })
  season!: number;

  @PrimaryColumn({ type: 'int' })
  team!: number;

  @Column({ type: 'int', nullable: true })
  points!: number | null;
}

@Entity({ name: 'tags' })
export class Tags {
  @PrimaryColumn({ type: 'varchar', length: 20 })
  code!: string;

  @Column({ type: 'text', nullable: true })
  label!: string | null;

  @OneToMany(() => PostTags, (t) => t.tags)
  post_tags!: PostTags[];
}

@Entity({ name: 'users' })
export class Users {
  @PrimaryGeneratedColumn('increment', { type: 'int' })
  id!: number;

  @Column({ type: 'varchar', length: 255, unique: true, comment: 'Where receipts go; it\'s unique.\nKept lower case, \\ trimmed.' })
  email!: string;

  @Column({ type: 'text', nullable: true })
  name!: string | null;

  @Column({ type: 'datetime', precision: 3, default: () => 'CURRENT_TIMESTAMP(3)' })
  created_at!: Date;

  @Column({ type: 'timestamp', nullable: true, default: () => 'CURRENT_TIMESTAMP', onUpdate: 'CURRENT_TIMESTAMP' })
  joined!: Date | null;

  @Column({ type: 'boolean', default: true })
  active!: boolean;

  @Column({ type: 'json', nullable: true })
  settings!: unknown;

  @Column({ type: 'varchar', length: 36, default: () => '(uuid())' })
  uid!: string;

  @Column({ type: 'int', unsigned: true, default: 0 })
  visits!: number;

  @OneToMany(() => Invites, (t) => t.users)
  invites!: Invites[];

  @OneToMany(() => Posts, (t) => t.author)
  posts_author!: Posts[];

  @OneToMany(() => Posts, (t) => t.editor)
  posts_editor!: Posts[];
}

@ViewEntity({ name: 'b_open_posts', expression: 'select `posts`.`id` AS `id`,`posts`.`title` AS `post title`,`posts`.`status` AS `status` from `posts` where `posts`.`status` <> \'done\' and `posts`.`title`  not like \'%draft%\'' })
export class BOpenPosts {
  @ViewColumn()
  id!: string;
  @ViewColumn({ name: 'post title' })
  post_title!: string;
  @ViewColumn()
  status!: string;
}

@ViewEntity({ name: 'a_open_titles', expression: 'select `b_open_posts`.`post title` AS `post title` from `b_open_posts`', dependsOn: ['b_open_posts'] })
export class AOpenTitles {
  @ViewColumn({ name: 'post title' })
  post_title!: string;
}

// TypeORM cannot declare sequences; create them before the tables:
// CREATE SEQUENCE `order_no` INCREMENT BY 5 MINVALUE 1 MAXVALUE 9223372036854775806 START WITH 1000 CACHE 10 NOCYCLE;

// TypeORM cannot declare triggers; create them in a migration:
// -- The mysql command-line client needs this between DELIMITER // and //.
// CREATE TRIGGER `posts_trim` BEFORE INSERT ON `posts` FOR EACH ROW BEGIN SET NEW.title = TRIM(NEW.title); SET NEW.score = COALESCE(NEW.score, 0); END;
