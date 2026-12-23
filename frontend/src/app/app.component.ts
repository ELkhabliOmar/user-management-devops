import { Component, OnInit, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { Role, User, UserInput, UserService } from './user.service';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [FormsModule],
  templateUrl: './app.component.html'
})
export class AppComponent implements OnInit {
  private readonly api = inject(UserService);
  users: User[] = [];
  loading = true;
  busy = false;
  loadError = '';
  actionError = '';
  notice = '';
  query = '';
  roleFilter: Role | 'all' = 'all';
  editorOpen = false;
  editingId: number | null = null;
  deletingUser: User | null = null;
  form: UserInput = this.emptyForm();

  ngOnInit(): void {
    void this.load();
  }

  private emptyForm(): UserInput {
    return { name: '', email: '', role: 'user' };
  }

  get filteredUsers(): User[] {
    const q = this.query.trim().toLowerCase();
    return this.users.filter(user =>
      (this.roleFilter === 'all' || user.role === this.roleFilter) &&
      [user.name, user.email].some(value => value.toLowerCase().includes(q))
    );
  }

  get adminCount(): number {
    return this.users.filter(user => user.role === 'admin').length;
  }

  initials(name: string): string {
    return name.trim().split(/\s+/).slice(0, 2).map(word => word.charAt(0)).join('').toUpperCase();
  }

  roleLabel(role: Role): string {
    return role === 'admin' ? 'Administrateur' : 'Utilisateur';
  }

  private errorMessage(error: unknown): string {
    if (error instanceof HttpErrorResponse) {
      if (error.error && typeof error.error.error === 'string') return error.error.error;
      if (error.status === 0 || error.status >= 500) return 'Le service est indisponible. Réessaie ou vérifie les conteneurs.';
      if (error.status === 429) return 'Trop de requêtes. Réessaie dans quelques secondes.';
      return 'La requête a échoué (HTTP ' + error.status + ').';
    }
    return 'Une erreur inattendue est survenue.';
  }

  async load(): Promise<void> {
    this.loading = true;
    this.loadError = '';
    try {
      this.users = await this.api.list();
    } catch (error) {
      this.loadError = this.errorMessage(error);
    } finally {
      this.loading = false;
    }
  }

  openCreate(): void {
    this.editingId = null;
    this.form = this.emptyForm();
    this.actionError = '';
    this.notice = '';
    this.editorOpen = true;
  }

  openEdit(user: User): void {
    this.editingId = user.id;
    this.form = { name: user.name, email: user.email, role: user.role };
    this.actionError = '';
    this.notice = '';
    this.editorOpen = true;
  }

  closeEditor(): void {
    if (!this.busy) {
      this.editorOpen = false;
      this.actionError = '';
    }
  }

  async save(): Promise<void> {
    if (this.busy) return;
    this.busy = true;
    this.actionError = '';
    const id = this.editingId;
    const input = { ...this.form };
    try {
      if (id === null) {
        const created = await this.api.create(input);
        this.users = [created, ...this.users];
        this.notice = 'Utilisateur ajouté.';
      } else {
        const updated = await this.api.update(id, input);
        this.users = this.users.map(user => user.id === id ? updated : user);
        this.notice = 'Utilisateur modifié.';
      }
      this.editorOpen = false;
    } catch (error) {
      this.actionError = this.errorMessage(error);
    } finally {
      this.busy = false;
    }
  }

  openDelete(user: User): void {
    this.deletingUser = user;
    this.actionError = '';
    this.notice = '';
  }

  closeDelete(): void {
    if (!this.busy) {
      this.deletingUser = null;
      this.actionError = '';
    }
  }

  async confirmDelete(): Promise<void> {
    if (!this.deletingUser || this.busy) return;
    const id = this.deletingUser.id;
    this.busy = true;
    this.actionError = '';
    try {
      await this.api.remove(id);
      this.users = this.users.filter(user => user.id !== id);
      this.notice = 'Utilisateur supprimé.';
      this.deletingUser = null;
    } catch (error) {
      this.actionError = this.errorMessage(error);
    } finally {
      this.busy = false;
    }
  }
}
