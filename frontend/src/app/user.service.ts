import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { firstValueFrom } from 'rxjs';

export type Role = 'user' | 'admin';
export interface UserInput {
  name: string;
  email: string;
  role: Role;
}
export interface User extends UserInput {
  id: number;
}

@Injectable({ providedIn: 'root' })
export class UserService {
  private readonly http = inject(HttpClient);
  private readonly url = '/api/users';

  list(): Promise<User[]> {
    return firstValueFrom(this.http.get<User[]>(this.url));
  }

  get(id: number): Promise<User> {
    return firstValueFrom(this.http.get<User>(this.url + '/' + id));
  }

  create(input: UserInput): Promise<User> {
    return firstValueFrom(this.http.post<User>(this.url, input));
  }

  update(id: number, input: UserInput): Promise<User> {
    return firstValueFrom(this.http.put<User>(this.url + '/' + id, input));
  }

  remove(id: number): Promise<void> {
    return firstValueFrom(this.http.delete<void>(this.url + '/' + id));
  }
}
