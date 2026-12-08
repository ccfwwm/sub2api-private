import copy
import contextlib
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec=importlib.util.spec_from_file_location('numa_experiment',Path(__file__).with_name('numa_experiment.py'))
numa=importlib.util.module_from_spec(spec)
spec.loader.exec_module(numa)


def datasets():
    before={'start':0,'end':86400,'rows':[]}
    after={'start':90000,'end':176400,'rows':[]}
    for data,latency in ((before,1000),(after,800)):
        for bucket in (-1,0,1,2,3):
            data['rows'].append({'kind':'latency','bucket':bucket,'dimensions':['/v1/responses','model','/v1/responses',1,2,'high','',False],
                'requests':1000,'samples':1000,'p50':latency,'p95':latency*2,'p99':latency*3,'input_p50':2000,'cache_fraction':.5})
            data['rows'].append({'kind':'outcomes','bucket':bucket,'dimensions':['/v1/responses','model','/v1/responses',1,2],
                'requests':1000,'failures':5})
    samples=[{'phase':'observing','timestamp':90000+i*60,'healthy':True,'node_busy_pct':{'1':5},
              'containers':[{'cpu_pressure':{'some':{'avg60':0}}}]} for i in range(1440)]
    return before,after,samples


class EvaluationTests(unittest.TestCase):
    def test_consistent_matched_improvement_passes(self):
        result=numa.evaluate(*datasets())
        self.assertTrue(result['keep'],result['reasons'])

    def test_short_window_cannot_pass(self):
        b,a,s=datasets(); a['end']-=1
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_missing_samples_cannot_pass(self):
        b,a,s=datasets(); del s[600:620]
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_input_or_cache_change_blocks_comparison(self):
        for field,value in (('input_p50',4000),('cache_fraction',.9)):
            b,a,s=datasets(); a['rows'][0][field]=value
            self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_error_increase_blocks(self):
        b,a,s=datasets(); a['rows'][1]['failures']=6
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_p95_regression_blocks_despite_better_median(self):
        b,a,s=datasets(); a['rows'][0]['p95']=2200
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_one_good_quarter_not_stable(self):
        b,a,s=datasets()
        for row in a['rows']:
            if row['kind']=='latency' and row['bucket'] in (1,2,3):
                row['p50']=1100; row['p95']=2200
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_saturation_and_health_failures_block(self):
        b,a,s=datasets(); s[5]['healthy']=False
        self.assertFalse(numa.evaluate(b,a,s)['keep'])
        s[5]['healthy']=True; s[5]['node_busy_pct']['1']=90
        s[5]['containers'][0]['cpu_pressure']['some']['avg60']=10
        self.assertFalse(numa.evaluate(b,a,s)['keep'])

    def test_new_unmatched_traffic_blocks(self):
        b,a,s=datasets(); row=copy.deepcopy(a['rows'][0]); row['dimensions'][3]=99; row['samples']=10000
        a['rows'].append(row)
        self.assertFalse(numa.evaluate(b,a,s)['keep'])


class SafetyTests(unittest.TestCase):
    def test_cpu_ranges(self):
        self.assertEqual(numa.cpus('1,3,5-7'),{1,3,5,6,7})

    def test_readonly_sql_and_qualified_bounds(self):
        with patch.object(numa,'command',return_value='[]') as run:
            numa.metrics(100,200)
            args=run.call_args.args[0]
            query=run.call_args.kwargs['stdin']
        self.assertIn('default_transaction_read_only=on',' '.join(args))
        self.assertIn('ul.created_at < to_timestamp(200.0)',query)
        self.assertIn('stream=true',query)
        self.assertNotIn('credentials',query)

    def test_partial_apply_rollback_only_restores_owned_changes(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory=Path(temporary)
            original=[{'name':'a','id':'id-a','cpus':'','effective_cpus':'0-3'},
                      {'name':'b','id':'id-b','cpus':'','effective_cpus':'0-3'}]
            numa.save(directory/'manifest.json',{'status':'applying','original':original,'target_cpus':'1,3'})
            current=[{**original[0],'cpus':'1,3'},original[1]]
            with patch.object(numa,'inventory',side_effect=[[current[0]],[{**original[0],'effective_cpus':'0-3'}],[original[1]]]),patch.object(numa,'command') as run:
                result=numa.rollback(directory,'test')
            self.assertEqual(result['status'],'rolled_back')
            run.assert_called_once_with(['docker','update','--cpuset-cpus','0-3','id-a'])

    def test_external_affinity_never_overwritten(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory=Path(temporary)
            old={'name':'a','id':'id-a','cpus':'','effective_cpus':'0-3'}
            numa.save(directory/'manifest.json',{'status':'observing','original':[old],'target_cpus':'1,3'})
            with patch.object(numa,'inventory',return_value=[{**old,'cpus':'2'}]),patch.object(numa,'command') as run:
                result=numa.rollback(directory,'test')
            self.assertEqual(result['status'],'rollback_needs_inspection')
            run.assert_not_called()

    def test_systemd_guard_does_not_undo_accepted_result(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory=Path(temporary); numa.save(directory/'manifest.json',{'status':'kept'})
            with patch.object(numa,'command') as run:
                result=numa.rollback(directory,'guard')
            self.assertEqual(result['status'],'kept'); run.assert_not_called()

    def test_missing_container_does_not_block_restoring_others(self):
        with tempfile.TemporaryDirectory() as temporary:
            directory=Path(temporary)
            original=[{'name':'a','id':'id-a','cpus':'','effective_cpus':'0-3'},
                      {'name':'b','id':'id-b','cpus':'','effective_cpus':'0-3'}]
            numa.save(directory/'manifest.json',{'status':'observing','original':original,'target_cpus':'1,3'})
            with patch.object(numa,'inventory',side_effect=[RuntimeError('not found'),
                  [{**original[1],'cpus':'1,3'}],[original[1]]]),patch.object(numa,'command') as run:
                result=numa.rollback(directory,'test')
            self.assertEqual(result['status'],'rollback_needs_inspection')
            run.assert_called_once_with(['docker','update','--cpuset-cpus','0-3','id-b'])

    def test_acceptance_persists_only_affinity_without_recreation(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary); directory=root/'trial'; directory.mkdir()
            numa.save(directory/'before.json',{'rows':[]})
            (directory/'samples.jsonl').write_text('')
            overlay={'services':{'sub2api':{'cpuset':'1,3'},'postgres':{'cpuset':'1,3'},'redis':{'cpuset':'1,3'}}}
            numa.save(directory/'candidate-compose.json',overlay)
            manifest={'observe_start':0,'observe_end':86400,'original':[], 'target_cpus':'1,3','fingerprint':{}}
            with patch.object(numa,'STATE',root),patch.object(numa,'PRODUCTION',root),\
                 patch.object(numa,'operations_lock',contextlib.nullcontext),\
                 patch.object(numa,'metrics',return_value={}),patch.object(numa,'evaluate',return_value={'keep':True}),\
                 patch.object(numa,'verify'),patch.object(numa,'fingerprint',return_value={}),\
                 patch.object(numa,'inventory',return_value=[]),patch.object(numa,'command') as run:
                result=numa.finalize(directory,manifest)
            self.assertEqual(result['status'],'kept')
            self.assertEqual(numa.read(root/'capacity-compose.yml'),overlay)
            self.assertTrue(all(call.args[0][-2:]==['config','--quiet'] for call in run.call_args_list))

    def test_existing_persistent_overlay_is_never_replaced(self):
        with tempfile.TemporaryDirectory() as temporary:
            root=Path(temporary); directory=root/'trial'; directory.mkdir()
            numa.save(directory/'before.json',{'rows':[]}); (directory/'samples.jsonl').write_text('')
            (root/'capacity-compose.yml').write_text('operator-owned')
            manifest={'observe_start':0,'observe_end':86400,'original':[], 'target_cpus':'1,3','fingerprint':{}}
            with patch.object(numa,'STATE',root),patch.object(numa,'operations_lock',contextlib.nullcontext),\
                 patch.object(numa,'metrics',return_value={}),patch.object(numa,'evaluate',return_value={'keep':True}),\
                 patch.object(numa,'verify'),patch.object(numa,'fingerprint',return_value={}):
                with self.assertRaisesRegex(RuntimeError,'overlay exists'):
                    numa.finalize(directory,manifest)
            self.assertEqual((root/'capacity-compose.yml').read_text(),'operator-owned')


if __name__=='__main__':
    unittest.main()
