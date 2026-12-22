package jobs

// errWorkerLost is recorded for a job whose worker died on its last allowed
// attempt, e.g. because the job crashed the process.
const errWorkerLost = "worker lost on last attempt (crashed or killed mid-run)"
