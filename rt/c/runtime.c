/* Cool runtime: built-in methods, allocation, boxing and runtime errors.
 * The layouts here must match the ones codegen emits. */
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct desc desc;
typedef struct object { desc *desc; } object;
typedef struct string { desc *desc; int32_t len; char *chars; } string;
/* An array starts like a string: desc, length, data; then the element size. */
typedef struct array { desc *desc; int32_t len; char *chars; int32_t elem_size; } array;
typedef struct intbox { desc *desc; int32_t val; } intbox;
typedef struct boolbox { desc *desc; uint8_t val; } boolbox;

struct desc {
    int32_t tag;
    int32_t size;
    string *name;
    desc *parent;
    object *(*new_)(void);
    void *methods[];
};

static desc *int_desc, *bool_desc, *string_desc, *array_desc;
static string *empty_string;

void cool_init(desc *i, desc *b, desc *s, desc *a, string *empty) {
    int_desc = i;
    bool_desc = b;
    string_desc = s;
    array_desc = a;
    empty_string = empty;
}

static _Noreturn void die(const char *where, const char *msg) {
    fflush(stdout);
    if (where)
        fprintf(stderr, "%s: runtime error: %s\n", where, msg);
    else
        fprintf(stderr, "runtime error: %s\n", msg);
    exit(1);
}

_Noreturn void cool_error(const char *where, const char *msg) { die(where, msg); }

void *cool_alloc(int32_t size) {
    void *p = calloc(1, (size_t)size);
    if (!p)
        die(NULL, "out of memory");
    return p;
}

object *cool_box_int(int32_t v) {
    intbox *b = cool_alloc(sizeof(intbox));
    b->desc = int_desc;
    b->val = v;
    return (object *)b;
}

object *cool_box_bool(int32_t v) {
    boolbox *b = cool_alloc(sizeof(boolbox));
    b->desc = bool_desc;
    b->val = v != 0;
    return (object *)b;
}

static string *make_string(char *chars, int32_t len) {
    string *s = cool_alloc(sizeof(string));
    s->desc = string_desc;
    s->len = len;
    s->chars = chars;
    return s;
}

int32_t cool_div(int32_t a, int32_t b, const char *where) {
    if (b == 0)
        die(where, "division by zero");
    if (b == -1)
        return (int32_t)(0u - (uint32_t)a); /* INT_MIN / -1 wraps, as + and * do */
    return a / b;
}

int32_t cool_is_subclass(desc *d, desc *target) {
    for (; d; d = d->parent)
        if (d == target)
            return 1;
    return 0;
}

_Noreturn void cool_case_nomatch(const char *where, object *o) {
    char msg[256];
    snprintf(msg, sizeof msg, "no case branch matches class %s", o->desc->name->chars);
    die(where, msg);
}

/* Equality of two objects: the same object, or equal values of Int,
 * Bool or String. */
int32_t cool_equals(object *a, object *b) {
    if (a == b)
        return 1;
    if (!a || !b || a->desc != b->desc)
        return 0;
    if (a->desc == int_desc)
        return ((intbox *)a)->val == ((intbox *)b)->val;
    if (a->desc == bool_desc)
        return ((boolbox *)a)->val == ((boolbox *)b)->val;
    if (a->desc == string_desc) {
        string *x = (string *)a, *y = (string *)b;
        return x->len == y->len && memcmp(x->chars, y->chars, (size_t)x->len) == 0;
    }
    return 0;
}

array *cool_array_new(int32_t len, int32_t elem_size, void *fill, const char *where) {
    if (len < 0)
        die(where, "negative array size");
    array *a = cool_alloc(sizeof(array));
    a->desc = array_desc;
    a->len = len;
    a->elem_size = elem_size;
    if ((int64_t)len * elem_size > INT32_MAX)
        die(where, "array too large");
    a->chars = cool_alloc(len > 0 ? len * elem_size : 1);
    if (fill)
        for (int32_t i = 0; i < len; i++)
            ((void **)a->chars)[i] = fill;
    return a;
}

/* Object */

object *Object_abort(object *self) {
    fflush(stdout);
    fprintf(stderr, "Abort called from class %s\n", self->desc->name->chars);
    exit(1);
}

string *Object_type_name(object *self) { return self->desc->name; }

object *Object_copy(object *self) {
    object *c = cool_alloc(self->desc->size);
    memcpy(c, self, (size_t)self->desc->size);
    if (self->desc == array_desc) { /* an array copy owns its elements */
        array *a = (array *)self, *b = (array *)c;
        int32_t n = a->len * a->elem_size;
        b->chars = cool_alloc(n > 0 ? n : 1);
        memcpy(b->chars, a->chars, (size_t)n);
    }
    return c;
}

/* IO */

object *IO_out_string(object *self, string *s) {
    fwrite(s->chars, 1, (size_t)s->len, stdout);
    return self;
}

object *IO_out_int(object *self, int32_t v) {
    printf("%d", v);
    return self;
}

/* Reads one line, without its newline. A line with a null byte reads as
 * the empty string, as in the reference runtime. */
string *IO_in_string(object *self) {
    (void)self;
    size_t cap = 64, len = 0;
    char *buf = malloc(cap);
    int c, has_null = 0;
    if (!buf)
        die(NULL, "out of memory");
    while ((c = getchar()) != EOF && c != '\n') {
        if (c == 0)
            has_null = 1;
        if (len + 1 >= cap) {
            cap *= 2;
            buf = realloc(buf, cap);
            if (!buf)
                die(NULL, "out of memory");
        }
        buf[len++] = (char)c;
    }
    if (has_null)
        len = 0;
    buf[len] = 0;
    return make_string(buf, (int32_t)len);
}

/* Reads one line and returns the integer at its start, or 0. */
int32_t IO_in_int(object *self) {
    string *line = IO_in_string(self);
    char *end;
    long v = strtol(line->chars, &end, 10);
    if (end == line->chars || v < INT32_MIN || v > INT32_MAX)
        return 0;
    return (int32_t)v;
}

/* String */

int32_t String_length(string *self) { return self->len; }

string *String_concat(string *self, string *s) {
    int32_t len = self->len + s->len;
    char *chars = cool_alloc(len + 1);
    memcpy(chars, self->chars, (size_t)self->len);
    memcpy(chars + self->len, s->chars, (size_t)s->len);
    return make_string(chars, len);
}

string *String_substr(string *self, int32_t i, int32_t l) {
    if (i < 0 || l < 0 || (int64_t)i + l > self->len)
        die(NULL, "substr out of range");
    char *chars = cool_alloc(l + 1);
    memcpy(chars, self->chars + i, (size_t)l);
    return make_string(chars, l);
}

/* Array */

int32_t Array_length(array *self) { return self->len; }
