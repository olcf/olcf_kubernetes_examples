#!/bin/bash


#curl -H @.env https://internal.s3m.olcf.ornl.gov/slurm/moderate/v0.0.44/lux/ping
curl -H @.env https://internal.s3m.olcf.ornl.gov/slurm/moderate/v0.0.44/lux/jobs

#curl -X POST -H @.env \
#        -H "Content-Type: application/json" \
#        https://internal.s3m.olcf.ornl.gov/slurm/moderate/v0.0.44/lux/job/submit \
#        -d '{
#          "job": {
#                 "name": "my-job",
#                 "account": "STF007",
#                 "partition": "batch",
#                 "minimum_nodes": 1,
#                 "tasks": 1,
#                 "time_limit": {"number": 60, "set": true},
#                 "current_working_directory": "/lustre/orion/stf007/proj-shared/atramirez/lux/hello_jobstep",
#                 "standard_output": "/lustre/orion/stf007/proj-shared/stf007_auser/hello_jobstep.out",
#                 "tres_per_job": "gres:gpu:1",
#                 "environment": ["PATH=/usr/bin","OMP_NUM_THREADS=1"],
#                 "script": "#!/bin/bash\nexec /bin/bash -l -c \"date\nmodule load rocm/7.2.4 amd-llvm/7.2.4 openmpi\nsrun -N1 -n1 --gpus-per-task 1 ./hello_jobstep\n\""
#          }
#        }'
