#include <assert.h>
#include "../../src/runtime/memory/memory.c"
#include "../../src/runtime/extensions/custom.h"

static size_t copies, joins, releases, peak;
static void *original;
static int identity_probe;
static const char *append_result;
static char *join;
static const char *same_text_destination;

static char *checked_concat(const char *left, const char *right) {
    char *result = dream_concat(left, right);
    joins++;
    if (append_result && strcmp(result, append_result) == 0) {
        assert(join == NULL && "the factory must create its final join once");
        join = result;
        if (strcmp(left, result) == 0)
            same_text_destination = left;
    }
    return result;
}

static char *checked_copy(const char *source) {
    char *result = dream_string_copy(source);
    if (result) {
        copies++;
        original = result;
        size_t live = 0;
        for (DrRef *ref = dr_head; ref; ref = ref->next) {
            assert(ref->refcount == 1);
            live++;
        }
        if (live > peak) peak = live;
    }
    return result;
}

static void checked_release(void *ptr) {
    if (!ptr) return;
    DrRef *ref = dr_head;
    while (ref && (void *)(ref + 1) != ptr) ref = ref->next;
    assert(ref && "release must target a live allocation base");
    assert(ref->refcount == 1 && "adoption preserves the original reference");
    if (identity_probe)
        assert(ptr == original && "caller releases the original factory allocation");
    if (ptr == same_text_destination) {
        // An empty operand leaves the old destination and its join equal in text.
        same_text_destination = NULL;
    } else if (append_result && strcmp(ptr, append_result) == 0) {
        if (ptr != join)
            fprintf(stderr, "caller released a copy while the returned join was still live\n");
        assert(ptr == join && "caller must release the original join");
        join = NULL;
    }
    releases++;
    dr_release(ptr);
}

static void checked_shutdown(void) {
    // Top-level storage has program lifetime; all scoped results are gone.
    assert(dr_head && dr_head->next == NULL && dr_head->refcount == 1);
    assert((void *)(dr_head + 1) == original);
    assert(strcmp(original, "global") == 0);
    dr_release_all();
}

#define dream_string_copy checked_copy
#define dream_concat checked_concat
#define dr_release checked_release
#define dr_release_all checked_shutdown
#define main dream_entry_main
#include DREAM_STRING_PROGRAM
#undef main
#undef dr_release_all
#undef dr_release
#undef dream_concat
#undef dream_string_copy

int main(void) {
    identity_probe = 1;
    for (size_t i = 0; i < 10000; i++) {
        DREAM_IDENTITY_PROBE();
        assert(dr_head == NULL);
        assert(copies == i + 1 && releases == i + 1);
        assert(peak == 1 && "repeated declarations need only one live result");
    }
    size_t before = copies;
    const char *result = DREAM_TRANSFER_PROBE();
    assert(copies == before + 1 && result == original);
    checked_release((void *)result);
    assert(dr_head == NULL);
    identity_probe = 0;
    copies = joins = releases = peak = 0;
    append_result = "startowned";
    for (size_t i = 0; i < 10000; i++) {
        DREAM_APPEND_PROBE();
        assert(join == NULL && dr_head == NULL);
        assert(copies == 2 * (i + 1) && joins == i + 1 && releases == 3 * (i + 1));
    }
    copies = joins = releases = peak = 0;
    append_result = "outer-startowned";
    for (size_t i = 0; i < 10000; i++) {
        DREAM_NESTED_APPEND_PROBE();
        assert(join == NULL && dr_head == NULL);
        assert(copies == 3 * (i + 1) && joins == 2 * (i + 1) && releases == 5 * (i + 1));
    }
    copies = joins = releases = peak = 0;
    append_result = "third-outer-startowned";
    for (size_t i = 0; i < 10000; i++) {
        DREAM_TRIPLE_APPEND_PROBE();
        assert(join == NULL && dr_head == NULL);
        assert(copies == 4 * (i + 1) && joins == 3 * (i + 1) && releases == 7 * (i + 1));
    }
    copies = joins = releases = peak = 0;
    append_result = "fourth-third-outer-startowned";
    for (size_t i = 0; i < 10000; i++) {
        assert(DREAM_FOURTH_APPEND_PROBE() == 1);
        assert(join == NULL && dr_head == NULL);
        assert(copies == 5 * (i + 1) && joins == 4 * (i + 1) && releases == 9 * (i + 1));
    }
    copies = joins = releases = peak = 0;
    char *backing = checked_copy("backing");
    append_result = "seed-backing";
    for (size_t i = 0; i < 10000; i++) {
        DREAM_BORROWED_APPEND_PROBE(backing);
        assert(join == NULL && dr_head && dr_head->next == NULL);
        assert((void *)(dr_head + 1) == backing && dr_head->refcount == 1);
        assert(strcmp(backing, "backing") == 0);
        assert(copies == i + 2 && joins == i + 1 && releases == 2 * (i + 1));
    }
    checked_release(backing);
    append_result = "seed-";
    DREAM_BORROWED_APPEND_PROBE(NULL);
    assert(join == NULL && same_text_destination == NULL && dr_head == NULL);
    assert(copies == 10002 && joins == 10001 && releases == 20003);
    copies = joins = releases = peak = 0;
    backing = checked_copy("backing");
    append_result = "outer-seed-backing";
    for (size_t i = 0; i < 10000; i++) {
        assert(DREAM_NESTED_BORROWED_APPEND_PROBE(backing) == 1);
        assert(join == NULL && dr_head && dr_head->next == NULL);
        assert((void *)(dr_head + 1) == backing && dr_head->refcount == 1);
        assert(strcmp(backing, "backing") == 0);
        assert(copies == 1 + 2 * (i + 1) && joins == 2 * (i + 1) && releases == 4 * (i + 1));
    }
    checked_release(backing);
    append_result = "outer-seed-";
    assert(DREAM_NESTED_BORROWED_APPEND_PROBE(NULL) == 1);
    assert(join == NULL && dr_head == NULL);
    assert(copies == 20003 && joins == 20002 && releases == 40005);
    copies = joins = releases = peak = 0;
    backing = checked_copy("backing");
    append_result = "third-outer-seed-backing";
    for (size_t i = 0; i < 10000; i++) {
        assert(DREAM_THIRD_BORROWED_APPEND_PROBE(backing) == 1);
        assert(join == NULL && dr_head && dr_head->next == NULL);
        assert((void *)(dr_head + 1) == backing && dr_head->refcount == 1);
        assert(strcmp(backing, "backing") == 0);
        assert(copies == 1 + 3 * (i + 1) && joins == 3 * (i + 1) && releases == 6 * (i + 1));
    }
    checked_release(backing);
    append_result = "third-outer-seed-";
    assert(DREAM_THIRD_BORROWED_APPEND_PROBE(NULL) == 1);
    assert(join == NULL && dr_head == NULL);
    assert(copies == 30004 && joins == 30003 && releases == 60007);
    copies = joins = releases = peak = 0;
    backing = checked_copy("backing");
    append_result = "fourth-third-outer-seed-backing";
    for (size_t i = 0; i < 10000; i++) {
        assert(DREAM_FOURTH_BORROWED_APPEND_PROBE(backing) == 1);
        assert(join == NULL && dr_head && dr_head->next == NULL);
        assert((void *)(dr_head + 1) == backing && dr_head->refcount == 1);
        assert(strcmp(backing, "backing") == 0);
        assert(copies == 1 + 4 * (i + 1) && joins == 4 * (i + 1) && releases == 8 * (i + 1));
    }
    checked_release(backing);
    append_result = "fourth-third-outer-seed-";
    assert(DREAM_FOURTH_BORROWED_APPEND_PROBE(NULL) == 1);
    assert(join == NULL && dr_head == NULL);
    assert(copies == 40005 && joins == 40004 && releases == 80009);
    append_result = NULL;
    copies = joins = releases = peak = 0;
    assert(dream_entry_main() == 0);
    assert(copies == DREAM_EXPECTED_COPIES);
    // Nine joins across joinedTwice(), joinedThrice(), and joinedFourTimes(), plus nine others.
    assert(joins == 18 && releases == copies + joins - 1);
    assert(dr_head == NULL);
    return 0;
}
