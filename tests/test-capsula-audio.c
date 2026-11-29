
#include <assert.h>
#include <stdio.h>
#include <stdint.h>
static uint64_t get_absolute_time_in_ns(void) { return 0; }
#include "capsula-audio-helpers.h"
int main(void) {
  const double desired[]={.010,.020,.050,.100,.200,.350};
  for (unsigned i=0;i<sizeof(desired)/sizeof(*desired);++i) {
    size_t threshold=capsula_start_bytes(44100,2,4,desired[i]);
    assert(threshold<=ceil(44100*desired[i])*8);
    assert(threshold<=44100*.021*8);
  }
  assert(capsula_db_percent(-22.5) == 36);
  assert(capsula_db_percent(-20) == 42);
  assert(capsula_db_percent(-15) == 60);
  assert(capsula_db_percent(-7.5) == 78);
  int previous = -1;
  for (int i=0; i<=3000; ++i) {
    int p = capsula_db_percent(-30.0 + i/100.0);
    assert(p >= previous && (p == 100 || p % 6 == 0));
    assert(capsula_db_percent((capsula_sender_unit(p)-1.0)*30.0) == p);
    previous = p;
  }
  assert(previous == 100);
  assert(capsula_db_percent(-144)==0);
  puts("PASS startup thresholds and station volume curve and reverse feedback");
}
