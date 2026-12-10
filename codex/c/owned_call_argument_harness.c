#include <assert.h>
#include "../../src/runtime/memory/memory.c"
#include "../../src/runtime/extensions/custom.h"
#include "../../src/runtime/io/console.h"

static size_t copies, joins, releases, null_releases, writes, lines;
static int checking_identity, observed;
static size_t expected_joins;
static char *original, *intermediate;
static const char *borrowed_backing;
static char *borrowed_slot;
static const char *identity_backing, *identity_input;
static size_t backing_reads;
static const char *const join_text[] = {
    "startowned", "outer-startowned", "third-outer-startowned",
    "fourth-third-outer-startowned",
};

static void check_identity_backing(DrRef *ref) {
    assert(ref && (void *)(ref + 1) == identity_backing &&
           !ref->next && ref->refcount == 1 && strcmp(identity_backing, "backing") == 0);
}

static char *checked_copy(const char *source) {
    if (borrowed_backing) {
        assert(!borrowed_slot && !original && !observed &&
               "release the printed original join before the next call");
        assert(dr_head && (void *)(dr_head + 1) == borrowed_backing &&
               !dr_head->next && dr_head->refcount == 1);
    }
    char *ptr = dream_string_copy(source);
    assert(ptr);
    copies++;
    if (borrowed_backing) borrowed_slot = ptr;
    if (checking_identity) {
        assert(!original && !observed && dr_head && !dr_head->next);
        assert((void *)(dr_head + 1) == ptr);
        original = ptr;
    }
    return ptr;
}

static char *checked_concat(const char *left, const char *right) {
    char *ptr = dream_concat(left, right);
    if (borrowed_backing) {
        assert(ptr && left == borrowed_slot && !original && !observed && joins < 4);
        assert(dr_head && (void *)(dr_head + 1) == ptr && dr_head->refcount == 1);
        if (joins % 2 == 0) {
            assert(right == borrowed_backing && strcmp(ptr, "left-backing") == 0);
        } else {
            assert(right && !right[0] && strcmp(ptr, "left-") == 0);
        }
        original = ptr;
        joins++;
    } else if (expected_joins) {
        size_t index = joins % expected_joins;
        assert(ptr && !intermediate && !observed);
        assert(dr_head && (void *)(dr_head + 1) == ptr && dr_head->refcount == 1);
        const char *expected = join_text[index];
        if (identity_backing) {
            static const char *const identity_join_text[][2] = {
                {"left-", "left-backing"},
                {"outer-left-", "outer-left-backing"},
                {"third-outer-left-", "third-outer-left-backing"},
                {"fourth-third-outer-left-", "fourth-third-outer-left-backing"},
            };
            assert(index < sizeof identity_join_text / sizeof identity_join_text[0]);
            if (index == 0)
                assert(identity_input ? right == identity_input : right && !right[0]);
            expected = identity_join_text[index][identity_input != NULL];
        }
        assert(strcmp(ptr, expected) == 0);
        if (index == 0) {
            assert(!original);
        } else {
            assert(original && right == original);
            intermediate = original;
        }
        original = ptr;
        joins++;
    }
    return ptr;
}

static void observe_original(const char *ptr) {
    assert(ptr && ptr == original && !intermediate && !observed);
    assert(dr_head && (void *)(dr_head + 1) == ptr && dr_head->refcount == 1);
    if (borrowed_backing) {
        DrRef *backing = dr_head->next;
        assert(!borrowed_slot && backing && (void *)(backing + 1) == borrowed_backing);
        assert(backing->refcount == 1 && !backing->next);
        observed = 1;
        return;
    }
    assert(!expected_joins || joins % expected_joins == 0);
    if (identity_backing) {
        check_identity_backing(dr_head->next);
    } else {
        assert(!dr_head->next);
        const char *expected = expected_joins ? join_text[expected_joins - 1] : "owned";
        assert(strcmp(ptr, expected) == 0);
    }
    observed = 1;
}

static void checked_write(const char *ptr) {
    if (!checking_identity && !expected_joins && !borrowed_backing) {
        dr_console_write(ptr);
        return;
    }
    if (borrowed_backing) assert(joins == 2 * writes + 1);
    observe_original(ptr);
    writes++;
}

static void checked_writeln(const char *ptr) {
    if (!checking_identity && !expected_joins && !borrowed_backing) {
        dr_console_writeln(ptr);
        return;
    }
    if (identity_backing && ptr != original) {
        assert(!original && !observed &&
               "release the original join before reading the caller's backing");
        assert(identity_input ? ptr == identity_input : ptr && strcmp(ptr, "missing") == 0);
        assert(joins == expected_joins * (backing_reads + 1));
        check_identity_backing(dr_head);
        backing_reads++;
        return;
    }
    if (borrowed_backing) assert(joins == 2 * lines + 2);
    observe_original(ptr);
    lines++;
}

static void checked_release(void *ptr) {
    if (!ptr) {
        // Scope cleanup of the uninitialized string is a no-op after all four calls.
        assert(!original && !borrowed_slot && !observed);
        if (borrowed_backing) assert(joins == 4 && writes == 2 && lines == 2);
        null_releases++;
        dr_release(ptr);
        return;
    }
    DrRef *ref = dr_head;
    while (ref && (void *)(ref + 1) != ptr) ref = ref->next;
    assert(ref && ref->refcount == 1);
    if (intermediate && ptr == intermediate) {
        assert(original && !observed);
        intermediate = NULL;
    }
    if (borrowed_backing && borrowed_slot) {
        assert(ptr == borrowed_slot && original && !observed);
        borrowed_slot = NULL;
    } else if (borrowed_backing || checking_identity || (expected_joins && ptr == original)) {
        assert(ptr == original && observed);
        original = NULL;
        observed = 0;
    }
    releases++;
    dr_release(ptr);
}

static void checked_shutdown(void) {
    assert(!dr_head);
    dr_release_all();
}

#define dream_string_copy checked_copy
#define dream_concat checked_concat
#define dr_console_write checked_write
#define dr_console_writeln checked_writeln
#define dr_release checked_release
#define dr_release_all checked_shutdown
#define main dream_entry_main
#include DREAM_STRING_PROGRAM
#undef main
#undef dr_release_all
#undef dr_release
#undef dr_console_writeln
#undef dr_console_write
#undef dream_concat
#undef dream_string_copy

int main(void) {
    checking_identity = 1;
    for (size_t i = 1; i <= 10000; i++) {
        DREAM_IDENTITY_PROBE();
        assert(copies == 3 * i && releases == 3 * i);
        assert(writes == 2 * i && lines == i);
        assert(!original && !observed && !dr_head);
    }
    checking_identity = 0;
    expected_joins = 1;
    copies = releases = writes = lines = 0;
    for (size_t i = 1; i <= 10000; i++) {
        assert(DREAM_JOIN_OUTPUT_PROBE() == 4);
        assert(!original && !observed && !dr_head);
        assert(copies == 8 * i && joins == 4 * i && releases == 12 * i);
        assert(writes == 2 * i && lines == 2 * i);
    }
    expected_joins = 2;
    copies = joins = releases = writes = lines = 0;
    for (size_t i = 1; i <= 10000; i++) {
        assert(DREAM_NESTED_OUTPUT_PROBE() == 4);
        assert(!original && !intermediate && !observed && !dr_head);
        assert(copies == 12 * i && joins == 8 * i && releases == 20 * i);
        assert(writes == 2 * i && lines == 2 * i);
    }
    expected_joins = 3;
    copies = joins = releases = writes = lines = 0;
    for (size_t i = 1; i <= 10000; i++) {
        assert(DREAM_TRIPLE_OUTPUT_PROBE() == 4);
        assert(!original && !intermediate && !observed && !dr_head);
        assert(copies == 16 * i && joins == 12 * i && releases == 28 * i);
        assert(writes == 2 * i && lines == 2 * i);
    }
    expected_joins = 4;
    copies = joins = releases = writes = lines = 0;
    for (size_t i = 1; i <= 10000; i++) {
        assert(DREAM_FOURTH_OUTPUT_PROBE() == 4);
        assert(!original && !intermediate && !observed && !dr_head);
        assert(copies == 20 * i && joins == 16 * i && releases == 36 * i);
        assert(writes == 2 * i && lines == 2 * i);
    }
    expected_joins = 0;
    assert(null_releases == 0);
    char *backing = dream_string_copy("backing");
    assert(backing);
    borrowed_backing = backing;
    for (size_t i = 0; i < 10000; i++) {
        copies = joins = releases = null_releases = writes = lines = 0;
        assert(DREAM_BORROWED_OUTPUT_PROBE(backing) == 4);
        assert(copies == 4 && joins == 4 && releases == 8 && null_releases == 1);
        assert(writes == 2 && lines == 2 && !borrowed_slot && !original && !observed);
        assert(dr_head && (void *)(dr_head + 1) == backing && !dr_head->next &&
               dr_head->refcount == 1 && strcmp(backing, "backing") == 0);
    }
    borrowed_backing = NULL;
    identity_backing = backing;
    expected_joins = 2;
    for (size_t i = 0; i <= 10000; i++) {
        identity_input = i < 10000 ? backing : NULL;
        copies = joins = releases = null_releases = writes = lines = backing_reads = 0;
        assert(DREAM_SECOND_BORROWED_OUTPUT_PROBE(identity_input) == 4);
        assert(copies == 8 && joins == 8 && releases == 16 && null_releases == 0);
        assert(writes == 2 && lines == 2 && backing_reads == 4);
        assert(!original && !intermediate && !observed);
        check_identity_backing(dr_head);
    }
    expected_joins = 3;
    for (size_t i = 0; i <= 10000; i++) {
        identity_input = i < 10000 ? backing : NULL;
        copies = joins = releases = null_releases = writes = lines = backing_reads = 0;
        assert(DREAM_THIRD_BORROWED_OUTPUT_PROBE(identity_input) == 4);
        assert(copies == 12 && joins == 12 && releases == 24 && null_releases == 0);
        assert(writes == 2 && lines == 2 && backing_reads == 4);
        assert(!original && !intermediate && !observed);
        check_identity_backing(dr_head);
    }
    expected_joins = 4;
    for (size_t i = 0; i <= 10000; i++) {
        identity_input = i < 10000 ? backing : NULL;
        copies = joins = releases = null_releases = writes = lines = backing_reads = 0;
        assert(DREAM_FOURTH_BORROWED_OUTPUT_PROBE(identity_input) == 4);
        assert(copies == 16 && joins == 16 && releases == 32 && null_releases == 0);
        assert(writes == 2 && lines == 2 && backing_reads == 4);
        assert(!original && !intermediate && !observed);
        check_identity_backing(dr_head);
    }
    identity_backing = NULL;
    expected_joins = 0;
    dr_release(backing);
    assert(!dr_head);
    copies = releases = null_releases = 0;
    assert(dream_entry_main() == 0);
    assert(copies == 104 && releases == 184 && null_releases == 1 && !dr_head);
    return 0;
}
