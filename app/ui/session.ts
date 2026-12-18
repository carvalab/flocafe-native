// The signed-in staff member, kept in one TS place for Go calls. Go checks the
// role again against the database; this value only names the actor.
let signedIn: any = null;

export function setSessionUser(user: any) {
  signedIn = user;
}

export function currentUser(): any {
  return signedIn;
}

export function currentUserID(): string {
  return signedIn ? String(signedIn.id || "") : "";
}
